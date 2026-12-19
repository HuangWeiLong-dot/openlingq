package com.openlingq.app.data

import com.openlingq.app.AppContainer
import java.io.IOException
import java.time.OffsetDateTime
import java.time.format.DateTimeFormatter
import java.util.TimeZone
import kotlinx.serialization.builtins.serializer
import retrofit2.HttpException

/** What the lesson player needs from the server; a fake stands in for it in tests. */
interface GuidedSource {
    /** Starts a lesson or a unit test, or carries on with the one left unfinished on this device. */
    suspend fun play(start: StartAttempt): AttemptProgress

    suspend fun progress(attemptId: Long): AttemptProgress

    suspend fun answer(attemptId: Long, answer: GuidedAnswer): AnswerResult

    /**
     * Finishes the attempt, [finishedAt] being when its last exercise was answered; null when
     * offline, in which case it was queued to send later, still counting on the day it was finished.
     */
    suspend fun complete(attemptId: Long, start: StartAttempt?, finishedAt: OffsetDateTime): AttemptResult?
}

/**
 * Guided courses. Answers are checked on the server, so playing needs the
 * network; the catalogue and paths are cached to browse offline, and a
 * finished lesson or a new daily goal is queued when the server can't be
 * reached, like the reader's writes.
 */
class GuidedRepository(private val container: AppContainer) : GuidedSource {
    private val api get() = container.api()
    private val learning get() = container.learning
    private val cache get() = container.database.cache()

    suspend fun catalogue() = learning.load(catalogueKey(), Catalogue.serializer()) { api.guided() }

    suspend fun cachedCatalogue(): Catalogue? = learning.cached(catalogueKey(), Catalogue.serializer())

    suspend fun path(slug: String) = learning.load(pathKey(slug), CoursePath.serializer()) { api.guidedCourse(slug) }

    suspend fun cachedPath(slug: String): CoursePath? = learning.cached(pathKey(slug), CoursePath.serializer())

    suspend fun stats() = learning.load("guided:stats", StudyStats.serializer()) { api.studyStats() }

    override suspend fun play(start: StartAttempt): AttemptProgress {
        val key = openKey(start)
        learning.cached(key, Long.serializer())?.let { id ->
            val open = try {
                api.attempt(id)
            } catch (e: HttpException) {
                null // Gone, or someone else's after a sign-in as another user.
            }
            if (open != null && !open.finished) return open
        }
        val attempt = api.startAttempt(start)
        learning.store(key, Long.serializer(), attempt.id)
        return AttemptProgress(attempt)
    }

    override suspend fun progress(attemptId: Long) = api.attempt(attemptId)

    override suspend fun answer(attemptId: Long, answer: GuidedAnswer) = api.answerExercise(attemptId, answer)

    override suspend fun complete(attemptId: Long, start: StartAttempt?, finishedAt: OffsetDateTime): AttemptResult? {
        val body = completionBody(finishedAt)
        val result = try {
            api.completeAttempt(attemptId, body)
        } catch (_: IOException) {
            // Completing is safe to send again: the server answers a finished attempt with the same result.
            container.outbox.add("POST", "guided/attempts/$attemptId/completion", ApiJson.encodeToString(CompletionBody.serializer(), body))
            OutboxWorker.schedule(container.context)
            null
        }
        if (start != null) cache.remove(openKey(start))
        if (result != null) keepStats(result.stats)
        return result
    }

    /** Opens a completed unit's reading as a library lesson, for the reader. */
    suspend fun openReading(unitId: Long): Lesson = api.openReading(unitId)

    /** Chooses the daily goal; the stats with it, or null when it was queued to send later. */
    suspend fun setGoal(goal: Int): StudyStats? {
        val body = DailyGoal(goal, timeZone())
        val stats = learning.submit("PUT", "guided/goal", ApiJson.encodeToString(DailyGoal.serializer(), body)) {
            api.setDailyGoal(body)
        }
        val known = stats ?: (learning.cached("guided:stats", StudyStats.serializer()) ?: cachedCatalogue()?.stats)?.let { it.copy(dailyGoal = goal, goalMet = it.todayXp >= goal) }
        known?.let { keepStats(it) }
        return stats
    }

    /** Keeps the cached catalogue's stats current, so the goal and streak read right offline. */
    private suspend fun keepStats(stats: StudyStats) {
        learning.store("guided:stats", StudyStats.serializer(), stats)
        cachedCatalogue()?.let { learning.store(catalogueKey(), Catalogue.serializer(), it.copy(stats = stats)) }
    }

    // The course texts come in the interface language, so their cache is kept by it.
    private fun catalogueKey() = catalogueKey(AppContainer.interfaceLanguage())

    private fun pathKey(slug: String) = pathKey(slug, AppContainer.interfaceLanguage())

    /** The attempt left open on this device for a lesson or a unit test. */
    private fun openKey(start: StartAttempt) =
        start.lessonId?.let { "guided:open:lesson:$it" } ?: "guided:open:unit:${start.unitId}"

    companion object {
        /** Where the catalogue is cached for an interface language. */
        fun catalogueKey(interfaceLanguage: String) = "guided:$interfaceLanguage"

        /** Where a course's path is cached for an interface language. */
        fun pathKey(slug: String, interfaceLanguage: String) = "guided:path:$slug:$interfaceLanguage"

        /** The learner's IANA time zone, so the server's "today" is theirs. */
        fun timeZone(): String = TimeZone.getDefault().id

        private val RFC3339 = DateTimeFormatter.ofPattern("uuuu-MM-dd'T'HH:mm:ssXXX")

        /** RFC 3339 with the offset, to the second: 2026-12-17T23:40:00+01:00. */
        fun rfc3339(time: OffsetDateTime): String = time.format(RFC3339)

        /** What completing sends: the learner's time zone, and when the lesson was finished, in that zone. */
        fun completionBody(finishedAt: OffsetDateTime, zone: String = timeZone()) = CompletionBody(zone, rfc3339(finishedAt))
    }
}
