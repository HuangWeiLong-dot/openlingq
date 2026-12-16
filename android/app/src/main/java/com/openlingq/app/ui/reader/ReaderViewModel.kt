package com.openlingq.app.ui.reader

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.openlingq.app.AppContainer
import com.openlingq.app.R
import com.openlingq.app.data.Entry
import com.openlingq.app.data.LessonStatus
import com.openlingq.app.data.MineSentence
import com.openlingq.app.data.Reader
import com.openlingq.app.data.SaveTerm
import com.openlingq.app.data.ServerAddress
import com.openlingq.app.data.TermStatus
import com.openlingq.app.data.TermView
import com.openlingq.app.playback.LessonAudio
import com.openlingq.app.reading.LessonText
import com.openlingq.app.reading.Selection
import com.openlingq.app.ui.components.userMessage
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

data class ReaderState(
    val reader: Reader? = null,
    val text: LessonText? = null,
    val terms: Map<String, TermView> = emptyMap(),
    val selection: Selection? = null,
    val completed: Boolean = false,
    val finishing: Boolean = false,
    val loading: Boolean = true,
    val offline: Boolean = false,
    val error: String? = null,
) {
    val selectedText: String get() = selection?.let { text?.textOf(it) }.orEmpty()
}

/** What is typed in the word sheet, which may not be saved yet. */
data class WordDraft(val meaning: String, val lemma: String) {
    companion object {
        fun of(term: TermView?) = WordDraft(term?.meaning.orEmpty(), term?.lemma.orEmpty())
    }
}

sealed interface ReaderEvent {
    data class Message(val text: String) : ReaderEvent
    data class Open(val lessonId: Long) : ReaderEvent
}

class ReaderViewModel(private val container: AppContainer, private val id: Long) : ViewModel() {
    private val learning = container.learning
    private val _state = MutableStateFlow(ReaderState())
    val state = _state.asStateFlow()
    private val _events = MutableSharedFlow<ReaderEvent>(extraBufferCapacity = 4)
    val events = _events.asSharedFlow()
    private val _entries = MutableStateFlow<Map<String, Entry>>(emptyMap())

    /** Dictionary entries looked up so far, by word. */
    val entries = _entries.asStateFlow()

    var audio: LessonAudio? = null
        private set

    init {
        viewModelScope.launch {
            learning.cachedReader(id)?.let { show(it, offline = false) }
            load()
        }
    }

    fun load() {
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                val loaded = learning.reader(id)
                show(loaded.value, loaded.offline)
                if (loaded.value.lesson.status == LessonStatus.Processing) {
                    delay(2_500)
                    load()
                }
            } catch (e: Exception) {
                _state.update {
                    it.copy(loading = false, error = if (it.reader == null) e.userMessage(container.context) else null)
                }
            }
        }
    }

    private suspend fun show(reader: Reader, offline: Boolean) {
        val current = _state.value
        val text = if (current.text != null && current.reader?.sentences == reader.sentences) current.text
        else withContext(Dispatchers.Default) { LessonText(reader.sentences, reader.lesson.language, reader.language.spaceless) }
        _state.update {
            it.copy(
                reader = reader,
                text = text,
                terms = reader.terms.associateBy { term -> term.text },
                completed = reader.lesson.completedAt != null,
                loading = false,
                offline = offline,
                error = null,
            )
        }
        if (reader.hasAudio && audio == null) {
            val server = container.session.current?.server ?: return
            audio = LessonAudio(container.context, viewModelScope).also {
                it.load("${ServerAddress.apiBase(server)}lessons/${reader.lesson.id}/audio", reader.lesson.id, reader.lesson.title)
            }
        }
    }

    /** Taps a word: selects it, or deselects it when it was the selection already. */
    fun select(selection: Selection) = _state.update {
        it.copy(selection = if (it.selection == selection) null else selection)
    }

    /** Long-presses a word: grows the selection to it, making a phrase, when in the same sentence. */
    fun extendTo(selection: Selection) = _state.update { state ->
        val current = state.selection
        state.copy(
            selection = if (current != null && current.sentence == selection.sentence) {
                Selection(current.sentence, minOf(current.start, selection.start), maxOf(current.end, selection.end))
            } else selection,
        )
    }

    fun extendToNextWord() = _state.update { state ->
        val next = state.selection?.let { state.text?.extend(it) } ?: return@update state
        state.copy(selection = next)
    }

    fun clearSelection() = _state.update { it.copy(selection = null) }

    fun lookup(word: String, language: String) {
        if (word.isBlank() || _entries.value.containsKey(word)) return
        viewModelScope.launch {
            val lemma = _state.value.terms[word]?.lemma?.takeIf { it.isNotBlank() }
            val entry = runCatching { learning.lookup(language, word, lemma) }.getOrElse { Entry() }
            _entries.update { it + (word to entry) }
        }
    }

    /**
     * Saves a status with whatever the draft changed. A meaning or lemma that
     * didn't change is left out, so the server keeps it; an emptied one clears it.
     */
    fun save(text: String, status: TermStatus, draft: WordDraft) {
        val reader = _state.value.reader ?: return
        val current = _state.value.terms[text]
        val saved = WordDraft.of(current)
        val meaning = draft.meaning.trim().takeIf { it != saved.meaning }
        val lemma = draft.lemma.trim().takeIf { it != saved.lemma }
        val optimistic = TermView(
            id = current?.id ?: 0,
            text = text,
            status = status,
            meaning = if (meaning == null) current?.meaning else meaning.ifEmpty { null },
            lemma = if (lemma == null) current?.lemma else lemma.ifEmpty { null },
        )
        setTerms { it + (text to optimistic) }
        val context = _state.value.selection?.let { _state.value.text?.sentences?.getOrNull(it.sentence)?.sentence?.text }
        viewModelScope.launch {
            try {
                val result = learning.saveTerm(SaveTerm(reader.lesson.language, text, status, meaning, context, lemma))
                if (result != null) setTerms { terms -> withLemmaShared(terms + (result.text to result), result) }
            } catch (e: Exception) {
                setTerms { if (current == null) it - text else it + (text to current) }
                _events.tryEmit(ReaderEvent.Message(e.userMessage(container.context)))
            }
        }
    }

    /** Saves typed changes when there are any, as learning when the word was new. */
    fun saveDraft(text: String, draft: WordDraft) {
        val current = _state.value.terms[text]
        if (draft.meaning.trim() == current?.meaning.orEmpty() && draft.lemma.trim() == current?.lemma.orEmpty()) return
        save(text, current?.status ?: TermStatus.Learning, draft)
    }

    /**
     * Mines the selected sentence for the selected words, which become learning.
     * [done] hears whether it was saved, or queued to send later.
     */
    fun mine(translation: String, done: (Boolean) -> Unit) {
        val state = _state.value
        val reader = state.reader ?: return
        val selection = state.selection ?: return
        val lesson = state.text ?: return
        val text = state.selectedText
        val current = state.terms[text]
        if (current?.status != TermStatus.Learning) {
            setTerms { it + (text to TermView(current?.id ?: 0, text, TermStatus.Learning, current?.meaning, current?.lemma)) }
        }
        val sentence = MineSentence(
            language = reader.lesson.language,
            text = text,
            sentence = lesson.sentences[selection.sentence].sentence.text,
            phrase = lesson.phraseOf(selection),
            translation = translation.trim().ifEmpty { null },
        )
        viewModelScope.launch {
            try {
                val mined = learning.mine(sentence)
                if (mined != null) setTerms { it + (mined.term.text to mined.term) }
                done(true)
            } catch (e: Exception) {
                setTerms { if (current == null) it - text else it + (text to current) }
                _events.tryEmit(ReaderEvent.Message(e.userMessage(container.context)))
                done(false)
            }
        }
    }

    /** Forgets a word, so it shows as new again. */
    fun forget(text: String) {
        val term = _state.value.terms[text] ?: return
        setTerms { it - text }
        if (term.id != 0L) viewModelScope.launch { runCatching { learning.deleteTerm(term.id) } }
    }

    fun openNeighbour(lessonId: Long) {
        _events.tryEmit(ReaderEvent.Open(lessonId))
    }

    fun finish() {
        val state = _state.value
        val reader = state.reader ?: return
        val text = state.text ?: return
        if (state.finishing) return
        val newWords = text.newWords(state.terms)
        _state.update { it.copy(finishing = true) }
        viewModelScope.launch {
            try {
                val known = learning.complete(reader.lesson.id, newWords)
                setTerms { terms ->
                    terms + newWords.associateWith { TermView(id = 0, text = it, status = TermStatus.Known) }
                }
                _state.update { it.copy(completed = true, finishing = false, selection = null) }
                val message = if (known == null) container.context.getString(R.string.reader_finish_queued)
                else container.context.resources.getQuantityString(R.plurals.reader_known_added, known, known)
                val next = reader.next
                if (next != null) {
                    learning.notice = message
                    _events.tryEmit(ReaderEvent.Open(next.id))
                } else {
                    _events.tryEmit(ReaderEvent.Message(message))
                }
            } catch (e: Exception) {
                _state.update { it.copy(finishing = false) }
                _events.tryEmit(ReaderEvent.Message(e.userMessage(container.context)))
            }
        }
    }

    /** Other forms of the same lemma share its status, as on the web. */
    private fun withLemmaShared(terms: Map<String, TermView>, saved: TermView): Map<String, TermView> {
        val lemma = saved.lemma ?: return terms
        return terms.mapValues { (key, term) ->
            if (term.lemma == lemma || key == lemma) term.copy(status = saved.status) else term
        }
    }

    private fun setTerms(change: (Map<String, TermView>) -> Map<String, TermView>) {
        _state.update { it.copy(terms = change(it.terms)) }
        val state = _state.value
        val reader = state.reader ?: return
        viewModelScope.launch { learning.keep(reader.copy(terms = state.terms.values.toList())) }
    }

    override fun onCleared() {
        audio?.release()
    }
}
