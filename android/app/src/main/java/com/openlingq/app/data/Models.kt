package com.openlingq.app.data

import kotlinx.serialization.ExperimentalSerializationApi
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonNamingStrategy

@OptIn(ExperimentalSerializationApi::class)
val ApiJson = Json {
    ignoreUnknownKeys = true
    coerceInputValues = true
    encodeDefaults = true
    // Leaving out a null field means "keep it" for POST /terms, so nulls are never sent.
    explicitNulls = false
    namingStrategy = JsonNamingStrategy.SnakeCase
}

@Serializable
data class Instance(
    val name: String,
    val registration: Boolean = false,
    val providers: Providers = Providers(),
    val languages: List<Language> = emptyList(),
    val desertant: DesertAntSettings = DesertAntSettings(),
    val speech: SpeechOffer = SpeechOffer(),
)

/** The languages to speak with Gradium's Phonon on the device, and where their files are. */
@Serializable
data class SpeechOffer(val phonon: List<PhononLanguage> = emptyList())

@Serializable
data class PhononLanguage(
    val language: String,
    val model: String = "",
    /** The checkpoint's commit: a new one means new files. */
    val revision: String = "",
    val license: String = "",
    val sampleRate: Int = 24_000,
    val files: PhononFiles = PhononFiles(),
    val voice: PhononVoiceFile = PhononVoiceFile(),
)

@Serializable
data class PhononFiles(val config: String = "", val tokenizer: String = "", @SerialName("weights_q8") val weightsQ8: String = "")

@Serializable
data class PhononVoiceFile(val name: String = "", val url: String = "")

/**
 * Desert Ant Labs' on-device models (desertant.com). Servers from before the
 * field leave it out: the models then run, without a key.
 */
@Serializable
data class DesertAntSettings(val enabled: Boolean = true, val apiKey: String = "")

/** Which outside sign-in providers the server is set up for. */
@Serializable
data class Providers(val google: Boolean = false)

@Serializable
data class Language(
    val code: String,
    val name: String,
    val spaceless: Boolean = false,
    val rtl: Boolean = false,
)

@Serializable
data class User(
    val id: Long,
    val name: String,
    val email: String,
    val studyLanguage: String? = null,
)

@Serializable
data class Credentials(val email: String, val password: String, val deviceName: String)

@Serializable
data class SocialCode(val code: String, val verifier: String)

@Serializable
data class SignedIn(val token: String, val user: User)

@Serializable
data class Profile(val user: User, val due: Int = 0)

@Serializable
data class StudyLanguage(val language: String)

@Serializable
data class Dashboard(
    val stats: Stats? = null,
    val recent: List<Lesson> = emptyList(),
    /** The streak, XP and daily goal; servers from before guided courses leave it out. */
    val study: StudyStats? = null,
    /** The guided course played last in the study language. */
    val guided: CourseProgress? = null,
)

@Serializable
data class Stats(
    val known: Int = 0,
    val learning: Int = 0,
    val due: Int = 0,
    val lessons: Int = 0,
    val completed: Int = 0,
    val reviewedToday: Int = 0,
    val history: List<HistoryDay> = emptyList(),
)

@Serializable
data class HistoryDay(val day: String, val total: Int = 0)

@Serializable
enum class LessonKind {
    @SerialName("text") Text,
    @SerialName("article") Article,
    @SerialName("book") Book,
    @SerialName("youtube") YouTube,
    @SerialName("audio") Audio,
}

@Serializable
enum class LessonStatus {
    @SerialName("ready") Ready,
    @SerialName("processing") Processing,
    @SerialName("failed") Failed,
}

@Serializable
data class Lesson(
    val id: Long,
    val title: String,
    val language: String,
    val kind: LessonKind = LessonKind.Text,
    val status: LessonStatus = LessonStatus.Ready,
    val courseId: Long? = null,
    val position: Int = 0,
    val error: String? = null,
    val sourceUrl: String? = null,
    val youtubeId: String? = null,
    val openedAt: String? = null,
    val completedAt: String? = null,
    val createdAt: String? = null,
    val sentencesCount: Int? = null,
    val course: Course? = null,
)

@Serializable
data class Course(
    val id: Long,
    val title: String,
    val language: String,
    val author: String? = null,
    val lessonsCount: Int = 0,
    val updatedAt: String? = null,
)

@Serializable
data class Library(val lessons: List<Lesson> = emptyList(), val courses: List<Course> = emptyList())

@Serializable
data class CourseDetail(val course: Course, val lessons: List<Lesson> = emptyList())

@Serializable
data class NewLesson(val title: String, val language: String, val text: String)

@Serializable
data class LinkImport(val url: String, val language: String)

/** A word the device heard in a recording, in seconds from its start: POST /imports/audio's transcript. */
@Serializable
data class TimedWord(val text: String, val start: Double, val end: Double)

@Serializable
data class LessonTitle(val title: String)

@Serializable
data class Sentence(
    val id: Long,
    val position: Int,
    val paragraph: Int,
    val text: String,
    val startMs: Long? = null,
    val endMs: Long? = null,
)

@Serializable
data class Neighbour(val id: Long, val title: String)

@Serializable
data class Reader(
    val lesson: Lesson,
    val sentences: List<Sentence> = emptyList(),
    val terms: List<TermView> = emptyList(),
    val language: Language,
    val hasAudio: Boolean = false,
    val previous: Neighbour? = null,
    val next: Neighbour? = null,
)

@Serializable
enum class TermStatus {
    @SerialName("learning") Learning,
    @SerialName("known") Known,
    @SerialName("ignored") Ignored,
}

@Serializable
data class TermView(
    val id: Long,
    val text: String,
    val status: TermStatus,
    val meaning: String? = null,
    val lemma: String? = null,
)

@Serializable
data class Term(
    val id: Long,
    val language: String,
    val text: String,
    val status: TermStatus,
    val lemmaId: Long? = null,
    val meaning: String? = null,
    val context: String? = null,
    val srsInterval: Int = 0,
    val srsReps: Int = 0,
    val dueAt: String? = null,
    /** Sentences mined for the card; only review cards carry them. */
    val sentences: List<MinedSentence> = emptyList(),
)

/** A sentence saved to practise a word or phrase: reviews hide [phrase] and ask for it. */
@Serializable
data class MinedSentence(
    val id: Long,
    val termId: Long = 0,
    val text: String,
    /** The words to hide, exactly as [text] writes them. */
    val phrase: String,
    val translation: String? = null,
    val own: Boolean = false,
)

/** A sentence to mine for the word or phrase saved as [text]. */
@Serializable
data class MineSentence(
    val language: String,
    val text: String,
    val sentence: String,
    val phrase: String? = null,
    val translation: String? = null,
    val own: Boolean = false,
)

@Serializable
data class Mined(val sentence: MinedSentence, val term: TermView)

@Serializable
data class TermPage(
    val data: List<Term> = emptyList(),
    val currentPage: Int = 1,
    val lastPage: Int = 1,
    val total: Int = 0,
)

/** A word to save. A null meaning, context or lemma is left out, keeping what the server has; an empty one clears it. */
@Serializable
data class SaveTerm(
    val language: String,
    val text: String,
    val status: TermStatus,
    val meaning: String? = null,
    val context: String? = null,
    val lemma: String? = null,
)

@Serializable
data class Entry(
    val lemma: String? = null,
    val definitions: List<Definition> = emptyList(),
    /** The root form's definitions, when the word is an inflected form. */
    val lemmaDefinitions: List<Definition> = emptyList(),
)

@Serializable
data class Definition(val partOfSpeech: String? = null, val text: String = "")

@Serializable
data class Completion(val words: List<String>)

@Serializable
data class Completed(val known: Int = 0)

@Serializable
data class Cards(val cards: List<Term> = emptyList())

@Serializable
data class Answer(val termId: Long, val rating: Int)

@Serializable
data class ValidationError(val message: String? = null, val errors: Map<String, List<String>> = emptyMap())
