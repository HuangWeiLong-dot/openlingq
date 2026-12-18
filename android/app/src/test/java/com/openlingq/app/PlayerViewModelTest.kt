package com.openlingq.app

import androidx.lifecycle.SavedStateHandle
import com.openlingq.app.data.AnswerResult
import com.openlingq.app.data.Attempt
import com.openlingq.app.data.AttemptKind
import com.openlingq.app.data.AttemptLesson
import com.openlingq.app.data.AttemptProgress
import com.openlingq.app.data.AttemptResult
import com.openlingq.app.data.Exercise
import com.openlingq.app.data.ExerciseType
import com.openlingq.app.data.GivenAnswer
import com.openlingq.app.data.Gloss
import com.openlingq.app.data.GuidedAnswer
import com.openlingq.app.data.GuidedCourse
import com.openlingq.app.data.GuidedSource
import com.openlingq.app.data.StartAttempt
import com.openlingq.app.data.Verdict
import com.openlingq.app.ui.guided.PlayerViewModel
import com.openlingq.app.ui.guided.remainingTurns
import java.io.IOException
import java.time.OffsetDateTime
import java.time.ZoneOffset
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

private val course = GuidedCourse(1, "es-en", "es", "en", "Spanish")

private fun exercise(id: Long, type: ExerciseType = ExerciseType.Choose) =
    Exercise(id = id, type = type, prompt = "p$id", promptLanguage = "es", answerLanguage = "en", choices = listOf("a", "b"))

private fun lesson(vararg ids: Long) = Attempt(
    id = 7,
    kind = AttemptKind.Lesson,
    course = course,
    lesson = AttemptLesson(3, "Hello", tip = "Hola means hello."),
    newWords = listOf(Gloss("hola", "hello", new = true)),
    exercises = ids.map { exercise(it) },
)

/** The server, as the player sees it: answers "a" are right, and a first wrong answer comes back. */
private class FakeSource(
    var progress: AttemptProgress,
    var offline: Boolean = false,
) : GuidedSource {
    val sent = mutableListOf<GuidedAnswer>()
    val tried = mutableSetOf<Long>()
    var completions = 0
    val finishedAt = mutableListOf<OffsetDateTime>()
    var failNextAnswer = false
    var failNextCompletion = false
    var started: StartAttempt? = null

    override suspend fun play(start: StartAttempt): AttemptProgress {
        started = start
        return progress
    }

    override suspend fun progress(attemptId: Long) = progress

    override suspend fun answer(attemptId: Long, answer: GuidedAnswer): AnswerResult {
        if (failNextAnswer) {
            failNextAnswer = false
            throw IOException("offline")
        }
        sent += answer
        val first = tried.add(answer.exerciseId)
        return when {
            answer.skipped == true -> AnswerResult(Verdict.Skipped)
            answer.pairs != null -> AnswerResult(Verdict.Correct, note = "match")
            answer.answer == "a" -> AnswerResult(Verdict.Correct, expected = "a")
            else -> AnswerResult(Verdict.Wrong, expected = "a", retry = first)
        }
    }

    override suspend fun complete(attemptId: Long, start: StartAttempt?, finishedAt: OffsetDateTime): AttemptResult? {
        completions++
        this.finishedAt += finishedAt
        if (failNextCompletion) {
            failNextCompletion = false
            throw IllegalStateException("server error")
        }
        if (offline) return null
        val right = sent.groupBy { it.exerciseId }.count { (_, answers) -> answers.first().answer == "a" || answers.first().pairs != null }
        return AttemptResult(attemptId = attemptId, score = right, total = progress.attempt.exercises.size, xp = 10 + 5 * right)
    }
}

@OptIn(ExperimentalCoroutinesApi::class)
class PlayerViewModelTest {
    @Before
    fun setUp() = Dispatchers.setMain(UnconfinedTestDispatcher())

    @After
    fun tearDown() = Dispatchers.resetMain()

    @Test
    fun aLessonOpensWithItsTipThenPlaysEveryExercise() {
        val source = FakeSource(AttemptProgress(lesson(1, 2)))
        val model = PlayerViewModel(source, StartAttempt(lessonId = 3), SavedStateHandle())
        assertEquals(StartAttempt(lessonId = 3), source.started)
        assertTrue(model.state.value.intro)
        model.begin()
        assertFalse(model.state.value.intro)
        assertEquals(1L, model.state.value.current?.id)
        assertEquals(1, model.state.value.number)
        assertEquals(2, model.state.value.total)

        model.answer("a")
        assertEquals(Verdict.Correct, model.state.value.result?.verdict)
        model.next()
        assertEquals(2L, model.state.value.current?.id)
        model.answer("a")
        model.next()

        val done = model.state.value
        assertEquals(1, source.completions)
        assertEquals(2, done.completion?.score)
        assertEquals(20, done.completion?.xp)
        assertTrue(done.finished)
    }

    @Test
    fun aMissComesBackOnceAtTheEnd() {
        val source = FakeSource(AttemptProgress(lesson(1, 2)))
        val model = PlayerViewModel(source, StartAttempt(lessonId = 3), SavedStateHandle())
        model.begin()
        model.answer("b")
        val missed = model.state.value
        assertTrue(missed.result!!.retry)
        assertEquals(3, missed.total)
        model.next()
        model.answer("a")
        model.next()
        // The retry round: the missed exercise again.
        assertTrue(model.state.value.inRetryRound)
        assertEquals(1L, model.state.value.current?.id)
        assertEquals(3, model.state.value.number)
        model.answer("b")
        assertFalse(model.state.value.result!!.retry)
        model.next()
        // Missed twice: it doesn't come back again, and the lesson ends.
        assertEquals(1, source.completions)
        assertEquals(1, model.state.value.completion?.score)
    }

    @Test
    fun oneAnswerAtATimeAndNoNextBeforeTheVerdict() {
        val source = FakeSource(AttemptProgress(lesson(1, 2)))
        val model = PlayerViewModel(source, StartAttempt(lessonId = 3), SavedStateHandle())
        model.begin()
        model.next()
        assertEquals(0, model.state.value.position)
        model.answer("a")
        model.answer("b")
        assertEquals(1, source.sent.size)
    }

    @Test
    fun anAnswerThatDidntGoThroughCanBeSentAgain() {
        val source = FakeSource(AttemptProgress(lesson(1)))
        val model = PlayerViewModel(source, StartAttempt(lessonId = 3), SavedStateHandle())
        model.begin()
        source.failNextAnswer = true
        model.answer("a")
        assertNotNull(model.state.value.answerFailure)
        assertNull(model.state.value.result)
        assertFalse(model.state.value.sending)
        model.answer("a")
        assertNull(model.state.value.answerFailure)
        assertEquals(Verdict.Correct, model.state.value.result?.verdict)
    }

    @Test
    fun matchingSkippingAndSpeakingAnswerLikeTheWeb() {
        val attempt = lesson(1).copy(
            exercises = listOf(exercise(1, ExerciseType.Match), exercise(2, ExerciseType.Listen), exercise(3, ExerciseType.Speak)),
        )
        val source = FakeSource(AttemptProgress(attempt))
        val model = PlayerViewModel(source, StartAttempt(lessonId = 3), SavedStateHandle())
        model.begin()
        model.matched(listOf("hola" to "hello", "adiós" to "goodbye"), mistakes = 2)
        model.next()
        model.skip()
        assertEquals(Verdict.Skipped, model.state.value.result?.verdict)
        model.next()
        model.answer("a")
        assertEquals(
            listOf(
                GuidedAnswer(1, pairs = listOf(listOf("hola", "hello"), listOf("adiós", "goodbye")), mistakes = 2),
                GuidedAnswer(2, skipped = true),
                GuidedAnswer(3, answer = "a"),
            ),
            source.sent,
        )
    }

    @Test
    fun finishingOfflineQueuesTheResult() {
        val source = FakeSource(AttemptProgress(lesson(1)), offline = true)
        val model = PlayerViewModel(source, StartAttempt(lessonId = 3), SavedStateHandle())
        model.begin()
        model.answer("a")
        model.next()
        assertTrue(model.state.value.completionQueued)
        assertNull(model.state.value.completion)
        assertTrue(model.state.value.finished)
    }

    @Test
    fun aRestartedAttemptCarriesOnWhereItWas() {
        val attempt = lesson(1, 2, 3)
        val answers = listOf(
            GivenAnswer(exerciseId = 1, verdict = Verdict.Wrong),
            GivenAnswer(exerciseId = 2, verdict = Verdict.Correct),
        )
        val source = FakeSource(AttemptProgress(attempt, answers))
        val saved = SavedStateHandle(mapOf(PlayerViewModel.ATTEMPT to 7L))
        val model = PlayerViewModel(source, StartAttempt(lessonId = 3), saved)
        // It was started before: no new attempt, and no intro again.
        assertNull(source.started)
        val state = model.state.value
        assertFalse(state.intro)
        assertEquals(listOf(3L, 1L), state.queue.map { it.id })
        assertEquals(3, state.number)
        assertEquals(4, state.total)
    }

    @Test
    fun theAttemptIdIsSavedForAfterProcessDeath() {
        val saved = SavedStateHandle()
        PlayerViewModel(FakeSource(AttemptProgress(lesson(1))), StartAttempt(lessonId = 3), saved)
        assertEquals(7L, saved.get<Long>(PlayerViewModel.ATTEMPT))
    }

    @Test
    fun aFinishedAttemptGoesStraightToTheResults() {
        val attempt = lesson(1)
        val source = FakeSource(AttemptProgress(attempt, listOf(GivenAnswer(exerciseId = 1, verdict = Verdict.Correct)), finished = true))
        val model = PlayerViewModel(source, StartAttempt(lessonId = 3), SavedStateHandle())
        assertEquals(1, source.completions)
        assertNotNull(model.state.value.completion)
    }

    @Test
    fun aUnitTestHasNoIntro() {
        val test = lesson(1).copy(kind = AttemptKind.Test, lesson = null, newWords = null)
        val model = PlayerViewModel(FakeSource(AttemptProgress(test)), StartAttempt(unitId = 1), SavedStateHandle())
        assertFalse(model.state.value.intro)
        assertEquals(1L, model.state.value.current?.id)
    }

    @Test
    fun aUnitTestGivesNoSecondTry() {
        val test = lesson(1, 2).copy(kind = AttemptKind.Test)
        val turns = remainingTurns(test, listOf(GivenAnswer(exerciseId = 1, verdict = Verdict.Wrong)))
        assertEquals(listOf(2L), turns.queue.map { it.id })
    }

    @Test
    fun remainingTurnsPutsFreshExercisesFirstThenMissedOnes() {
        val attempt = lesson(1, 2, 3, 4)
        val turns = remainingTurns(
            attempt,
            listOf(
                GivenAnswer(exerciseId = 2, verdict = Verdict.Wrong),
                GivenAnswer(exerciseId = 3, verdict = Verdict.Wrong),
                GivenAnswer(exerciseId = 3, verdict = Verdict.Correct, retry = true),
            ),
        )
        assertEquals(listOf(1L, 4L, 2L), turns.queue.map { it.id })
        assertEquals(2, turns.done)
        assertEquals(2, turns.retryFrom)
    }

    @Test
    fun aResumedLessonPlaysWhatTheServerSaysIsDueAgain() {
        val attempt = lesson(1, 2, 3, 4)
        // 1 was missed and sent back; 2 missed twice; 3 missed on a server that has since
        // closed its second try (it isn't due again), so only 1 comes back, after 4.
        val answers = listOf(
            GivenAnswer(exerciseId = 1, verdict = Verdict.Wrong, comesBack = true),
            GivenAnswer(exerciseId = 2, verdict = Verdict.Wrong, comesBack = true),
            GivenAnswer(exerciseId = 2, verdict = Verdict.Wrong, retry = true),
            GivenAnswer(exerciseId = 3, verdict = Verdict.Wrong),
        )
        val source = FakeSource(AttemptProgress(attempt, answers, dueAgain = listOf(1)))
        val model = PlayerViewModel(source, StartAttempt(lessonId = 3), SavedStateHandle(mapOf(PlayerViewModel.ATTEMPT to 7L)))
        val state = model.state.value
        assertEquals(listOf(4L, 1L), state.queue.map { it.id })
        assertEquals(1, state.retryFrom)
        assertEquals(4, state.number)
        assertEquals(5, state.total)
        model.answer("a")
        model.next()
        assertTrue(model.state.value.inRetryRound)
        assertEquals(1L, model.state.value.current?.id)
    }

    @Test
    fun dueAgainKeepsTheAttemptsOrderAndOnlyItsAnsweredExercises() {
        val attempt = lesson(1, 2, 3)
        val answers = listOf(
            GivenAnswer(exerciseId = 3, verdict = Verdict.Wrong, comesBack = true),
            GivenAnswer(exerciseId = 1, verdict = Verdict.Wrong, comesBack = true),
        )
        // Listed out of order, with an unknown id and an unanswered one: neither is played twice.
        val turns = remainingTurns(attempt, answers, dueAgain = listOf(3, 99, 1, 2))
        assertEquals(listOf(2L, 1L, 3L), turns.queue.map { it.id })
        assertEquals(1, turns.retryFrom)
    }

    @Test
    fun anEmptyDueAgainMeansNoRetryRound() {
        val attempt = lesson(1, 2)
        val turns = remainingTurns(attempt, listOf(GivenAnswer(exerciseId = 1, verdict = Verdict.Wrong)), dueAgain = emptyList())
        assertEquals(listOf(2L), turns.queue.map { it.id })
    }

    @Test
    fun withoutDueAgainTheRetryRoundIsDerivedFromTheAnswers() {
        val attempt = lesson(1, 2)
        val answers = listOf(GivenAnswer(exerciseId = 1, verdict = Verdict.Wrong))
        assertEquals(listOf(2L, 1L), remainingTurns(AttemptProgress(attempt, answers)).queue.map { it.id })
    }

    @Test
    fun completingSendsWhenTheLastExerciseWasAnswered() {
        val source = FakeSource(AttemptProgress(lesson(1)))
        var clock = OffsetDateTime.of(2026, 12, 17, 23, 40, 0, 0, ZoneOffset.ofHours(1))
        val model = PlayerViewModel(source, StartAttempt(lessonId = 3), SavedStateHandle(), now = { clock })
        model.begin()
        model.answer("a")
        source.failNextCompletion = true
        model.next()
        assertNotNull(model.state.value.failure)
        // Tried again later, past midnight: still the time the lesson was finished.
        clock = clock.plusMinutes(30)
        model.finish()
        assertNotNull(model.state.value.completion)
        val finished = OffsetDateTime.of(2026, 12, 17, 23, 40, 0, 0, ZoneOffset.ofHours(1))
        assertEquals(listOf(finished, finished), source.finishedAt)
    }

    @Test
    fun aLessonFinishedOfflineIsQueuedWithItsTime() {
        val source = FakeSource(AttemptProgress(lesson(1)), offline = true)
        val at = OffsetDateTime.of(2026, 12, 17, 23, 59, 30, 0, ZoneOffset.ofHours(-5))
        val model = PlayerViewModel(source, StartAttempt(lessonId = 3), SavedStateHandle(), now = { at })
        model.begin()
        model.answer("a")
        model.next()
        assertTrue(model.state.value.completionQueued)
        assertEquals(listOf(at), source.finishedAt)
    }
}
