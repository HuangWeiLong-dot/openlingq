package com.openlingq.app.ui.guided

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.openlingq.app.data.AnswerResult
import com.openlingq.app.data.Attempt
import com.openlingq.app.data.AttemptKind
import com.openlingq.app.data.AttemptProgress
import com.openlingq.app.data.AttemptResult
import com.openlingq.app.data.Exercise
import com.openlingq.app.data.GivenAnswer
import com.openlingq.app.data.GuidedAnswer
import com.openlingq.app.data.GuidedSource
import com.openlingq.app.data.StartAttempt
import com.openlingq.app.data.Verdict
import java.time.OffsetDateTime
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

/**
 * The exercises still to play: those not answered yet, then those missed on
 * the first try, which come back once at the end. A restart carries on.
 */
data class Turns(val queue: List<Exercise>, val done: Int, val retryFrom: Int)

fun remainingTurns(attempt: Attempt, answers: List<GivenAnswer>, dueAgain: List<Long>? = null): Turns {
    val given = answers.groupBy { it.exerciseId }
    val fresh = attempt.exercises.filter { given[it.id].isNullOrEmpty() }
    val again = when {
        // The server says which exercises wait for their second try, in the attempt's order.
        dueAgain != null -> {
            val due = dueAgain.toSet()
            attempt.exercises.filter { it.id in due && !given[it.id].isNullOrEmpty() }
        }
        // Older servers: a stored answer's `retry` says it was the second try, so a miss waiting
        // for its second try is a lesson's lone wrong answer (a unit test gives no second try).
        attempt.kind != AttemptKind.Lesson -> emptyList()
        else -> attempt.exercises.filter { exercise -> given[exercise.id]?.let { it.size == 1 && it[0].verdict == Verdict.Wrong } == true }
    }
    return Turns(fresh + again, attempt.exercises.size - fresh.size, fresh.size)
}

/** [remainingTurns] of an attempt read back from the server. */
fun remainingTurns(progress: AttemptProgress) = remainingTurns(progress.attempt, progress.answers, progress.dueAgain)

data class PlayerState(
    val loading: Boolean = true,
    /** Why the attempt couldn't be loaded, started or finished. */
    val failure: Throwable? = null,
    val attempt: Attempt? = null,
    /** Before a lesson: its tip and new words. */
    val intro: Boolean = false,
    val queue: List<Exercise> = emptyList(),
    val position: Int = 0,
    val doneBefore: Int = 0,
    val retryFrom: Int = 0,
    /** The verdict on the current exercise, once checked. */
    val result: AnswerResult? = null,
    val sending: Boolean = false,
    /** Why the last answer didn't go through; the learner can send it again. */
    val answerFailure: Throwable? = null,
    val completing: Boolean = false,
    val completion: AttemptResult? = null,
    /** Finished offline: the result is queued and counts once the server is reachable. */
    val completionQueued: Boolean = false,
) {
    val current: Exercise? get() = queue.getOrNull(position)
    val number get() = doneBefore + position + 1
    val total get() = doneBefore + queue.size
    val inRetryRound get() = position >= retryFrom && current != null
    val progress get() = if (total == 0) 0f else (doneBefore + position).toFloat() / total
    val finished get() = completion != null || completionQueued
}

/**
 * Plays one lesson or unit test: each answer is checked on the server, a
 * miss comes back once at the end, and the attempt is finished when the last
 * exercise is answered. [start] begins one; the attempt's id is kept in
 * [saved], so a process killed in the middle carries on where it was.
 */
class PlayerViewModel(
    private val source: GuidedSource,
    private val start: StartAttempt?,
    private val saved: SavedStateHandle,
    /** The device's time, in its own zone; a test sets it. */
    private val now: () -> OffsetDateTime = { OffsetDateTime.now() },
) : ViewModel() {
    private val _state = MutableStateFlow(PlayerState())
    val state = _state.asStateFlow()

    private var attemptId: Long?
        get() = saved[ATTEMPT]
        set(value) {
            saved[ATTEMPT] = value
        }

    /** When the last exercise was answered, kept if completing has to be tried again. */
    private var finishedAt: OffsetDateTime? = null

    init {
        load()
    }

    fun load() {
        _state.value = PlayerState(loading = true)
        viewModelScope.launch {
            try {
                val id = attemptId
                val progress = if (id != null) source.progress(id) else source.play(start ?: error("Nothing to play"))
                show(progress)
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _state.value = PlayerState(loading = false, failure = e)
            }
        }
    }

    private fun show(progress: AttemptProgress) {
        val attempt = progress.attempt
        attemptId = attempt.id
        val turns = remainingTurns(progress)
        _state.value = PlayerState(
            loading = false,
            attempt = attempt,
            intro = attempt.kind == AttemptKind.Lesson && progress.answers.isEmpty() &&
                (!attempt.lesson?.tip.isNullOrBlank() || !attempt.newWords.isNullOrEmpty()),
            queue = turns.queue,
            doneBefore = turns.done,
            retryFrom = turns.retryFrom,
        )
        if (progress.finished || turns.queue.isEmpty()) finish()
    }

    fun begin() = _state.update { it.copy(intro = false) }

    /** Sends the answer to the current exercise; ignored while one is on its way or already checked. */
    fun submit(answer: GuidedAnswer) {
        val current = _state.value
        val exercise = current.current ?: return
        val id = current.attempt?.id ?: return
        if (current.sending || current.result != null) return
        _state.update { it.copy(sending = true, answerFailure = null) }
        viewModelScope.launch {
            try {
                val result = source.answer(id, answer.copy(exerciseId = exercise.id))
                _state.update { state ->
                    state.copy(
                        sending = false,
                        result = result,
                        queue = if (result.retry) state.queue + exercise else state.queue,
                    )
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _state.update { it.copy(sending = false, answerFailure = e) }
            }
        }
    }

    fun answer(text: String) = submit(GuidedAnswer(exerciseId = 0, answer = text))

    fun skip() = submit(GuidedAnswer(exerciseId = 0, skipped = true))

    fun matched(pairs: List<Pair<String, String>>, mistakes: Int) =
        submit(GuidedAnswer(exerciseId = 0, pairs = pairs.map { listOf(it.first, it.second) }, mistakes = mistakes))

    /** On to the next exercise, or to the results after the last. */
    fun next() {
        if (_state.value.result == null) return
        _state.update { it.copy(position = it.position + 1, result = null, answerFailure = null) }
        if (_state.value.current == null) finish()
    }

    fun finish() {
        val id = _state.value.attempt?.id ?: return
        if (_state.value.completing || _state.value.finished) return
        _state.update { it.copy(completing = true, failure = null) }
        val at = finishedAt ?: now().also { finishedAt = it }
        viewModelScope.launch {
            try {
                val result = source.complete(id, start, at)
                _state.update { it.copy(completing = false, completion = result, completionQueued = result == null) }
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                _state.update { it.copy(completing = false, failure = e) }
            }
        }
    }

    companion object {
        const val ATTEMPT = "attempt"
    }
}
