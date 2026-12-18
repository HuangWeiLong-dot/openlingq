package com.openlingq.app

import androidx.compose.ui.test.SemanticsNodeInteraction
import androidx.lifecycle.SavedStateHandle
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.test.performTextInput
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.openlingq.app.data.AnswerResult
import com.openlingq.app.data.Attempt
import com.openlingq.app.data.AttemptKind
import com.openlingq.app.data.AttemptLesson
import com.openlingq.app.data.AttemptProgress
import com.openlingq.app.data.AttemptResult
import com.openlingq.app.data.AttemptUnit
import com.openlingq.app.data.Exercise
import com.openlingq.app.data.ExerciseType
import com.openlingq.app.data.Gloss
import com.openlingq.app.data.GuidedAnswer
import com.openlingq.app.data.GuidedCourse
import com.openlingq.app.data.GuidedSource
import com.openlingq.app.data.StartAttempt
import com.openlingq.app.data.StudyStats
import com.openlingq.app.data.Verdict
import com.openlingq.app.speech.Voice
import com.openlingq.app.ui.guided.Player
import com.openlingq.app.ui.guided.PlayerViewModel
import com.openlingq.app.ui.theme.OpenLingQTheme
import java.time.OffsetDateTime
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith

/** A lesson with one exercise of each kind, and the right answers the fake server knows. */
private val lesson = Attempt(
    id = 1,
    kind = AttemptKind.Lesson,
    course = GuidedCourse(1, "es-en", "es", "en", "Spanish"),
    unit = AttemptUnit(1, "First words"),
    lesson = AttemptLesson(1, "Hello!", tip = "Hola is hello at any time of day."),
    newWords = listOf(Gloss("hola", "hello", new = true), Gloss("me llamo", "my name is", new = true)),
    exercises = listOf(
        Exercise(1, type = ExerciseType.Choose, prompt = "Hola", promptLanguage = "es", answerLanguage = "en", choices = listOf("Goodbye", "Hello", "Thanks")),
        Exercise(2, type = ExerciseType.Translate, prompt = "My name is Ana.", promptLanguage = "en", answerLanguage = "es"),
        Exercise(3, type = ExerciseType.Build, prompt = "My name is Pablo.", promptLanguage = "en", answerLanguage = "es", tiles = listOf("Pablo", "llamo", "Me", "te")),
        Exercise(4, type = ExerciseType.Match, promptLanguage = "es", answerLanguage = "en", pairs = listOf(listOf("hola", "hello"), listOf("adiós", "goodbye"))),
        Exercise(5, type = ExerciseType.Gap, promptLanguage = "es", answerLanguage = "es", text = "Me ___ Lucía.", choices = listOf("llamas", "llamo")),
        Exercise(6, type = ExerciseType.Listen, promptLanguage = "es", answerLanguage = "es", text = "Hola, me llamo Ana.", translation = "Hello, my name is Ana.", mode = "pick", choices = listOf("Hola, me llamo Ana.", "Adiós, Ana.")),
        Exercise(7, type = ExerciseType.Speak, promptLanguage = "es", answerLanguage = "es", text = "Me llamo Pablo."),
    ),
)

private val right = mapOf(1L to "Hello", 2L to "Me llamo Ana", 3L to "Me llamo Pablo", 5L to "llamo", 6L to "Hola, me llamo Ana.")

private class FakeServer : GuidedSource {
    val answers = mutableListOf<GuidedAnswer>()

    override suspend fun play(start: StartAttempt) = AttemptProgress(lesson)

    override suspend fun progress(attemptId: Long) = AttemptProgress(lesson)

    override suspend fun answer(attemptId: Long, answer: GuidedAnswer): AnswerResult {
        val first = answers.none { it.exerciseId == answer.exerciseId }
        answers += answer
        return when {
            answer.skipped == true -> AnswerResult(Verdict.Skipped)
            answer.pairs != null -> AnswerResult(Verdict.Correct, note = "match")
            answer.answer == right[answer.exerciseId] -> AnswerResult(Verdict.Correct, expected = answer.answer!!)
            else -> AnswerResult(Verdict.Wrong, expected = right[answer.exerciseId].orEmpty(), retry = first)
        }
    }

    override suspend fun complete(attemptId: Long, start: StartAttempt?, finishedAt: OffsetDateTime) =
        AttemptResult(attemptId, kind = AttemptKind.Lesson, score = 5, total = 6, passed = true, xp = 35, wordsAdded = 2, stats = StudyStats(streak = 3, todayXp = 35, dailyGoal = 20, goalMet = true))
}

/** A unit test of two translations, one with a slip of spelling, one with a note this app doesn't know. */
private val unitTest = Attempt(
    id = 2,
    kind = AttemptKind.Test,
    course = GuidedCourse(2, "it-en", "it", "en", "Italian"),
    unit = AttemptUnit(1, "First words"),
    exercises = listOf(
        Exercise(1, type = ExerciseType.Translate, prompt = "A little.", promptLanguage = "en", answerLanguage = "it"),
        Exercise(2, type = ExerciseType.Translate, prompt = "Good evening.", promptLanguage = "en", answerLanguage = "it"),
    ),
)

private class FakeTestServer : GuidedSource {
    var finishedAt: OffsetDateTime? = null

    override suspend fun play(start: StartAttempt) = AttemptProgress(unitTest)

    override suspend fun progress(attemptId: Long) = AttemptProgress(unitTest)

    override suspend fun answer(attemptId: Long, answer: GuidedAnswer) = when (answer.exerciseId) {
        1L -> AnswerResult(Verdict.NearMiss, expected = "Un po'.", note = "spelling")
        else -> AnswerResult(Verdict.NearMiss, expected = "Buonasera.", note = "some_new_note")
    }

    override suspend fun complete(attemptId: Long, start: StartAttempt?, finishedAt: OffsetDateTime): AttemptResult {
        this.finishedAt = finishedAt
        return AttemptResult(attemptId, kind = AttemptKind.Test, score = 2, total = 2, passed = true, xp = 20, unitCompleted = true)
    }
}

/** A device without a voice for Spanish: listening shows the meaning instead. */
private object Silent : Voice {
    override fun speaks(language: String) = false
    override fun speak(text: String, language: String, slowly: Boolean) = false
    override fun stop() = Unit
}

@RunWith(AndroidJUnit4::class)
class PlayerUiTest {
    @get:Rule
    val compose = createComposeRule()

    private fun SemanticsNodeInteraction.tap() = performScrollTo().performClick()

    private fun check() = compose.onNodeWithTag("check").tap()

    private fun next() = compose.onNodeWithTag("next").tap()

    @Test
    fun playsALessonWithEveryKindOfExerciseAndItsRetryRound() {
        val server = FakeServer()
        val model = PlayerViewModel(server, StartAttempt(lessonId = 1), SavedStateHandle())
        compose.setContent {
            OpenLingQTheme { Player(model, Silent, onClose = {}, onCourse = { _, _ -> }, onPlayNext = {}, onReview = {}) }
        }

        compose.onNodeWithContentDescription("Leave the lesson").assertIsDisplayed()
        // The tip and the new words first.
        compose.onNodeWithText("Hola is hello at any time of day.").assertIsDisplayed()
        compose.onNodeWithText("my name is").assertIsDisplayed()
        compose.onNodeWithText("Begin").performClick()

        // Choose.
        compose.onNodeWithText("Choose the right translation").assertIsDisplayed()
        compose.onNodeWithText("Hello").tap()
        check()
        compose.onNodeWithText("Correct!").assertIsDisplayed()
        next()

        // Translate, wrong on purpose: it comes back at the end.
        compose.onNodeWithText("Write this in spanish", ignoreCase = true).assertIsDisplayed()
        compose.onNodeWithTag("answer").performTextInput("Me llamo Pablo")
        check()
        compose.onNodeWithText("Not quite").assertIsDisplayed()
        compose.onNodeWithText("It comes back at the end of the lesson.").assertIsDisplayed()
        next()

        // Build with tiles; a tile goes back with a tap.
        compose.onNodeWithContentDescription("Add “Me”").tap()
        compose.onNodeWithContentDescription("Add “te”").tap()
        compose.onNodeWithContentDescription("Remove “te”").tap()
        compose.onNodeWithContentDescription("Add “llamo”").tap()
        compose.onNodeWithContentDescription("Add “Pablo”").tap()
        check()
        compose.onNodeWithText("Correct!").assertIsDisplayed()
        next()

        // Match: a wrong pair first, then both right; it checks itself.
        compose.onNodeWithText("hola").tap()
        compose.onNodeWithText("goodbye").tap()
        compose.onNodeWithText("hola and goodbye don't go together").assertIsDisplayed()
        compose.onNodeWithText("hola").tap()
        compose.onNodeWithText("hello").tap()
        compose.onNodeWithText("adiós").tap()
        compose.onNodeWithText("goodbye").tap()
        compose.onNodeWithText("All matched.").assertIsDisplayed()
        next()

        // Gap, from choices.
        compose.onNodeWithText("Choose the missing word").assertIsDisplayed()
        compose.onNodeWithText("llamo").tap()
        check()
        next()

        // Listen without a voice: the meaning stands in for the sound.
        compose.onNodeWithText("Which sentence means this?").assertIsDisplayed()
        compose.onNodeWithText("Hello, my name is Ana.").assertIsDisplayed()
        compose.onNodeWithText("Hola, me llamo Ana.").tap()
        check()
        next()

        // Speak, skipped.
        compose.onNodeWithText("Say this sentence").assertIsDisplayed()
        compose.onNodeWithText("Can't speak now").tap()
        compose.onNodeWithText("Skipped").assertIsDisplayed()
        next()

        // The retry round: the translation once more.
        compose.onNodeWithText("Your mistakes, once more").assertIsDisplayed()
        compose.onNodeWithTag("answer").performTextInput("Me llamo Ana")
        check()
        compose.onNodeWithText("Correct!").assertIsDisplayed()
        next()

        compose.waitUntil(5_000) { model.state.value.completion != null }
        compose.onNodeWithText("Lesson complete").assertIsDisplayed()
        compose.onNodeWithText("5 of 6 right on the first try").assertIsDisplayed()
        compose.onNodeWithText("+35 XP · 3-day streak").assertIsDisplayed()

        assertEquals(
            listOf(
                GuidedAnswer(1, answer = "Hello"),
                GuidedAnswer(2, answer = "Me llamo Pablo"),
                GuidedAnswer(3, answer = "Me llamo Pablo"),
                GuidedAnswer(4, pairs = listOf(listOf("hola", "hello"), listOf("adiós", "goodbye")), mistakes = 1),
                GuidedAnswer(5, answer = "llamo"),
                GuidedAnswer(6, answer = "Hola, me llamo Ana."),
                GuidedAnswer(7, skipped = true),
                GuidedAnswer(2, answer = "Me llamo Ana"),
            ),
            server.answers,
        )
    }

    @Test
    fun aUnitTestSaysSoAndShowsItsNotes() {
        val server = FakeTestServer()
        val model = PlayerViewModel(server, StartAttempt(unitId = 1), SavedStateHandle())
        compose.setContent {
            OpenLingQTheme { Player(model, Silent, onClose = {}, onCourse = { _, _ -> }, onPlayNext = {}, onReview = {}) }
        }

        // Its own wording to leave, not the lesson's.
        compose.onNodeWithContentDescription("Leave the test").assertIsDisplayed()
        compose.onNodeWithText("Unit test: First words").assertIsDisplayed()

        // A slip of spelling passes, with its note and the answer as written.
        compose.onNodeWithTag("answer").performTextInput("Un po.")
        check()
        compose.onNodeWithText("Correct!").assertIsDisplayed()
        compose.onNodeWithText("Watch the spelling:").assertIsDisplayed()
        compose.onNodeWithText("Un po'.").assertIsDisplayed()
        next()

        // A note this app doesn't know reads as no note: the right answer, plainly.
        compose.onNodeWithTag("answer").performTextInput("Buona sera.")
        check()
        compose.onNodeWithText("Correct!").assertIsDisplayed()
        compose.onNodeWithText("Right answer:").assertIsDisplayed()
        compose.onNodeWithText("Buonasera.").assertIsDisplayed()
        compose.onNodeWithText("some_new_note", substring = true).assertDoesNotExist()
        next()

        compose.waitUntil(5_000) { model.state.value.completion != null }
        assertNotNull(server.finishedAt)
    }
}
