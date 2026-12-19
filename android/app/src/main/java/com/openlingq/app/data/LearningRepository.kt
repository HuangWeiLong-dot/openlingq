package com.openlingq.app.data

import com.openlingq.app.AppContainer
import java.io.IOException
import kotlinx.serialization.builtins.ListSerializer
import okhttp3.MediaType.Companion.toMediaTypeOrNull
import okhttp3.MultipartBody
import okhttp3.RequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.serialization.KSerializer

/** A value from the server, or from the offline cache when the server can't be reached. */
data class Loaded<T>(val value: T, val offline: Boolean)

class LearningRepository(private val container: AppContainer) {
    private val api get() = container.api()
    private val cache get() = container.database.cache()
    private val language get() = container.session.current?.user?.studyLanguage.orEmpty()

    private val _dueCount = MutableStateFlow(0)

    /** How many words wait for review, for the Review tab's badge. */
    val dueCount: StateFlow<Int> = _dueCount.asStateFlow()

    /** A message for the next reader to show, such as "+12 known words" after finishing the previous chapter. */
    var notice: String? = null

    fun setDue(count: Int) {
        _dueCount.value = count.coerceAtLeast(0)
    }

    suspend fun dashboard() = load("dashboard:$language:${AppContainer.interfaceLanguage()}", Dashboard.serializer()) { api.dashboard() }
        .also { loaded -> loaded.value.stats?.let { setDue(it.due) } }

    suspend fun library() = load("library:$language", Library.serializer()) { api.library() }

    /** The library straight from the cache, to show something while it loads. */
    suspend fun cachedLibrary(): Library? = cached("library:$language", Library.serializer())

    /** Keeps the cached library in step after a rename or delete, so it doesn't come back offline. */
    suspend fun keep(library: Library) = store("library:$language", Library.serializer(), library)

    suspend fun course(id: Long) = load("course:$id", CourseDetail.serializer()) { api.course(id) }

    suspend fun reader(id: Long) = load(readerKey(id), Reader.serializer()) { api.reader(id) }

    suspend fun cachedReader(id: Long): Reader? = cached(readerKey(id), Reader.serializer())

    /** Keeps the reader's terms current in the cache, so it reopens offline as it was left. */
    suspend fun keep(reader: Reader) = store(readerKey(reader.lesson.id), Reader.serializer(), reader)

    suspend fun terms(status: TermStatus?, search: String, page: Int): Loaded<TermPage> {
        val statusName = status?.name?.lowercase()
        val fetch = suspend { api.terms(statusName, search.ifBlank { null }, page) }
        // Searches change with every keystroke: only plain pages are worth keeping offline.
        return if (search.isBlank()) load("terms:$language:$statusName:$page", TermPage.serializer(), fetch)
        else Loaded(fetch(), offline = false)
    }

    suspend fun reviews() = load("reviews:$language", Cards.serializer()) { api.reviews() }
        .also { setDue(it.value.cards.size) }

    suspend fun lookup(language: String, word: String, lemma: String? = null): Entry {
        val key = "lookup:$language:$word" + lemma?.let { ":$it" }.orEmpty()
        return load(key, Entry.serializer()) { api.lookup(language, word, lemma) }.value
    }

    suspend fun createLesson(title: String, language: String, text: String) =
        api.createLesson(NewLesson(title.trim(), language, text))

    suspend fun importArticle(url: String, language: String) = api.importArticle(LinkImport(url.trim(), language))

    suspend fun importVideo(url: String, language: String) = api.importVideo(LinkImport(url.trim(), language))

    /**
     * Uploads a recording. With [words], transcribed on this device, the lesson
     * is ready at once; without, the server transcribes it in the background.
     */
    suspend fun importAudio(audio: RequestBody, fileName: String, title: String, language: String, words: List<TimedWord>?): Lesson {
        val text = "text/plain".toMediaTypeOrNull()
        val file = MultipartBody.Part.createFormData("audio", fileName, audio)
        val transcript = words?.takeIf { it.isNotEmpty() }?.let {
            ApiJson.encodeToString(ListSerializer(TimedWord.serializer()), it).toRequestBody(text)
        }
        return api.importAudio(file, language.toRequestBody(text), title.trim().toRequestBody(text), transcript)
    }

    suspend fun renameLesson(id: Long, title: String) = api.renameLesson(id, LessonTitle(title.trim()))

    suspend fun deleteLesson(id: Long) {
        api.deleteLesson(id).requireSuccess()
        cache.remove(readerKey(id))
    }

    suspend fun deleteCourse(id: Long) {
        api.deleteCourse(id).requireSuccess()
        cache.remove("course:$id")
    }

    /** Saves a word; null when it was queued to send later. */
    suspend fun saveTerm(term: SaveTerm): TermView? =
        submit("POST", "terms", ApiJson.encodeToString(SaveTerm.serializer(), term)) { api.saveTerm(term) }

    suspend fun deleteTerm(id: Long) {
        submit("DELETE", "terms/$id", null) { api.deleteTerm(id).requireSuccess() }
    }

    /** Mines a sentence from a lesson; null when it was queued to send later. */
    suspend fun mine(sentence: MineSentence): Mined? =
        submit("POST", "sentences", ApiJson.encodeToString(MineSentence.serializer(), sentence)) { api.mine(sentence) }

    /** Adds a sentence the learner wrote. Never queued: the server checks that it uses the phrase. */
    suspend fun addOwnSentence(sentence: MineSentence): Mined = api.mine(sentence.copy(own = true))

    suspend fun deleteSentence(id: Long) {
        submit("DELETE", "sentences/$id", null) { api.deleteSentence(id).requireSuccess() }
    }

    suspend fun answer(termId: Long, rating: Int): Term? {
        val answer = Answer(termId, rating)
        if (rating > 1) setDue(_dueCount.value - 1)
        return submit("POST", "reviews", ApiJson.encodeToString(Answer.serializer(), answer)) { api.answer(answer) }
    }

    /** Finishes a lesson; the number of words that became known, or null when queued. */
    suspend fun complete(lessonId: Long, words: List<String>): Int? {
        val completion = Completion(words)
        val body = ApiJson.encodeToString(Completion.serializer(), completion)
        return submit("POST", "lessons/$lessonId/completion", body) { api.complete(lessonId, completion).known }
    }

    /**
     * Sends a write now when nothing is waiting before it, or queues it when
     * offline. Later writes queue behind earlier ones so the server sees them
     * in the order they were made.
     */
    internal suspend fun <T> submit(method: String, path: String, body: String?, direct: suspend () -> T): T? {
        if (container.outbox.isEmpty()) {
            try {
                return direct()
            } catch (_: IOException) {
            }
        }
        container.outbox.add(method, path, body)
        OutboxWorker.schedule(container.context)
        return null
    }

    internal suspend fun <T> load(key: String, serializer: KSerializer<T>, fetch: suspend () -> T): Loaded<T> = try {
        val value = fetch()
        store(key, serializer, value)
        Loaded(value, offline = false)
    } catch (e: IOException) {
        cached(key, serializer)?.let { Loaded(it, offline = true) } ?: throw e
    }

    internal suspend fun <T> cached(key: String, serializer: KSerializer<T>): T? =
        cache.get(key)?.let { runCatching { ApiJson.decodeFromString(serializer, it.json) }.getOrNull() }

    internal suspend fun <T> store(key: String, serializer: KSerializer<T>, value: T) {
        cache.put(CacheEntry(key, ApiJson.encodeToString(serializer, value), System.currentTimeMillis()))
    }

    private fun readerKey(id: Long) = "reader:$id"

    private fun retrofit2.Response<Unit>.requireSuccess() {
        if (!isSuccessful) throw retrofit2.HttpException(this)
    }
}
