package com.openlingq.app.ui.guided

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.snap
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.ArrowForward
import androidx.compose.material.icons.outlined.CheckCircle
import androidx.compose.material.icons.outlined.Close
import androidx.compose.material.icons.outlined.CloudOff
import androidx.compose.material.icons.outlined.EmojiEvents
import androidx.compose.material.icons.outlined.LocalFireDepartment
import androidx.compose.material.icons.outlined.Repeat
import androidx.compose.material.icons.outlined.Spa
import androidx.compose.material.icons.outlined.Star
import androidx.compose.material3.Button
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.createSavedStateHandle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.openlingq.app.R
import com.openlingq.app.data.Attempt
import com.openlingq.app.data.AttemptKind
import com.openlingq.app.data.AttemptResult
import com.openlingq.app.data.StartAttempt
import com.openlingq.app.speech.Voice
import com.openlingq.app.ui.components.ErrorState
import com.openlingq.app.ui.components.KeyShortcuts
import com.openlingq.app.ui.components.Loading
import com.openlingq.app.ui.components.Readable
import com.openlingq.app.ui.components.SectionCard
import com.openlingq.app.ui.components.appContainer
import com.openlingq.app.ui.components.isEnter
import com.openlingq.app.ui.components.reducedMotion
import com.openlingq.app.ui.components.userMessage
import com.openlingq.app.ui.settings.appLocale
import com.openlingq.app.ui.theme.neutralOutlinedButtonColors
import com.openlingq.app.ui.theme.neutralTextButtonColors
import com.openlingq.app.ui.theme.trackColor
import java.text.NumberFormat

/** The player for one lesson or unit test, on the app's server. */
@Composable
fun PlayerScreen(
    start: StartAttempt,
    onClose: () -> Unit,
    onCourse: (slug: String, title: String) -> Unit,
    onPlayNext: (StartAttempt) -> Unit,
    onReview: () -> Unit,
) {
    val container = appContainer()
    val key = start.lessonId?.let { "lesson:$it" } ?: "unit:${start.unitId}"
    val model: PlayerViewModel = viewModel(key = "player:$key") {
        PlayerViewModel(container.guided, start, createSavedStateHandle())
    }
    val voices = container.voices
    // A voice that becomes ready (TextToSpeech starting, a Phonon model installed) shows its buttons.
    voices.changes.collectAsStateWithLifecycle().value
    DisposableEffect(Unit) {
        onDispose {
            voices.stop()
            container.onDevice.releaseSpeech()
        }
    }
    Player(model, voices, onClose, onCourse, onPlayNext, onReview)
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun Player(
    model: PlayerViewModel,
    voice: Voice,
    onClose: () -> Unit,
    onCourse: (slug: String, title: String) -> Unit,
    onPlayNext: (StartAttempt) -> Unit,
    onReview: () -> Unit,
) {
    val state by model.state.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val attempt = state.attempt
    val title = when {
        attempt == null -> ""
        attempt.kind == AttemptKind.Test -> stringResource(R.string.guided_test_title, attempt.unit.title)
        else -> attempt.lesson?.title ?: attempt.unit.title
    }

    Scaffold(
        topBar = {
            TopAppBar(
                title = {
                    Column {
                        Text(title, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        if (attempt != null) {
                            Text(
                                attempt.course.title,
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                maxLines = 1,
                            )
                        }
                    }
                },
                navigationIcon = {
                    IconButton(onClick = onClose) {
                        Icon(
                            Icons.Outlined.Close,
                            stringResource(
                                when {
                                    state.finished -> R.string.guided_back_to_course
                                    attempt?.kind == AttemptKind.Test -> R.string.guided_quit_test
                                    else -> R.string.guided_quit
                                },
                            ),
                        )
                    }
                },
            )
        },
    ) { padding ->
        Box(Modifier.padding(padding).fillMaxSize().imePadding()) {
            val current = state.current
            when {
                state.loading -> Loading()
                attempt == null -> ErrorState(state.failure?.userMessage(context) ?: stringResource(R.string.error_generic), model::load)
                state.completion != null -> Readable(maxWidth = 640) {
                    Results(state.completion!!, attempt, { onCourse(attempt.course.slug, attempt.course.title) }, onPlayNext, onReview)
                }
                state.completionQueued -> Readable(maxWidth = 640) { Queued { onCourse(attempt.course.slug, attempt.course.title) } }
                current == null -> if (state.failure != null) {
                    ErrorState(state.failure!!.userMessage(context), model::finish)
                } else {
                    Loading()
                }
                state.intro -> Readable(maxWidth = 640) { Intro(attempt, voice, model::begin) }
                else -> Readable(maxWidth = 640) {
                    Turn(state, attempt, voice, model)
                }
            }
        }
    }
}

@Composable
private fun Turn(state: PlayerState, attempt: Attempt, voice: Voice, model: PlayerViewModel) {
    val reduced = reducedMotion()
    val progress by animateFloatAsState(state.progress, if (reduced) snap() else tween(300), label = "progress")
    val position = stringResource(R.string.guided_position, state.number, state.total)
    Column(Modifier.fillMaxSize().padding(horizontal = 16.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            LinearProgressIndicator(
                progress = { progress },
                modifier = Modifier.weight(1f).clearAndSetSemantics { contentDescription = position },
                trackColor = trackColor(),
            )
            Text(
                "${state.number}/${state.total}",
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.clearAndSetSemantics { },
            )
        }
        if (state.inRetryRound) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Icon(Icons.Outlined.Repeat, null, Modifier.size(16.dp))
                Text(stringResource(R.string.guided_retry_round), style = MaterialTheme.typography.labelLarge)
            }
        }
        // A fresh card for each turn, even when an exercise comes back.
        AnimatedContent(
            targetState = state.position,
            transitionSpec = {
                if (reduced) EnterTransition.None togetherWith ExitTransition.None else fadeIn(tween(200)) togetherWith fadeOut(tween(150))
            },
            modifier = Modifier.weight(1f),
            label = "turn",
        ) { turn ->
            val exercise = state.queue.getOrNull(turn) ?: return@AnimatedContent
            ExerciseCard(
                exercise = exercise,
                attempt = attempt,
                position = position,
                result = if (turn == state.position) state.result else null,
                sending = state.sending,
                failure = state.answerFailure,
                voice = voice,
                onAnswer = model::answer,
                onMatched = model::matched,
                onSkip = model::skip,
                onNext = model::next,
            )
        }
    }
}

/** Before a lesson: its tip, and the words it teaches. */
@Composable
private fun Intro(attempt: Attempt, voice: Voice, onBegin: () -> Unit) {
    // Begin stays in view below a long list of words; a keyboard's Enter begins too.
    KeyShortcuts { key -> if (isEnter(key)) onBegin else null }
    Column(Modifier.fillMaxSize()) {
        Column(Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(16.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
            SectionCard(attempt.lesson?.title, hint = attempt.unit.title) {
                val tip = attempt.lesson?.tip
                if (!tip.isNullOrBlank()) {
                    Surface(shape = MaterialTheme.shapes.medium, color = MaterialTheme.colorScheme.surfaceContainerHigh) {
                        Column(Modifier.fillMaxWidth().padding(12.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                            Text(stringResource(R.string.guided_tip), style = MaterialTheme.typography.labelLarge, modifier = Modifier.semantics { heading() })
                            Text(tip, style = MaterialTheme.typography.bodyMedium)
                        }
                    }
                }
                val words = attempt.newWords.orEmpty()
                if (words.isNotEmpty()) {
                    Text(stringResource(R.string.guided_new_words), style = MaterialTheme.typography.labelLarge, modifier = Modifier.semantics { heading() })
                    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                        words.forEach { word ->
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Row(Modifier.weight(1f).semantics(mergeDescendants = true) {}, verticalAlignment = Alignment.CenterVertically) {
                                    Text(word.text, style = MaterialTheme.typography.bodyLarge, fontWeight = FontWeight.Medium, modifier = Modifier.weight(1f))
                                    Text(word.gloss, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.weight(1f))
                                }
                                ListenIcon(word.text, attempt.course.language, voice)
                            }
                        }
                    }
                }
            }
        }
        Button(onClick = onBegin, modifier = Modifier.fillMaxWidth().padding(16.dp)) {
            Text(stringResource(R.string.guided_begin))
            Icon(Icons.AutoMirrored.Outlined.ArrowForward, null, Modifier.padding(start = 8.dp))
        }
    }
}

@Composable
private fun Results(
    completion: AttemptResult,
    attempt: Attempt,
    onClose: () -> Unit,
    onPlayNext: (StartAttempt) -> Unit,
    onReview: () -> Unit,
) {
    val locale = appLocale()
    val percent = NumberFormat.getPercentInstance(locale).format(attempt.passMark)
    val failedTest = completion.kind == AttemptKind.Test && !completion.passed
    val colors = guidedColors()
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(16.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        SectionCard(null) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                Icon(
                    if (failedTest) Icons.Outlined.Spa else Icons.Outlined.Star,
                    null,
                    Modifier.size(36.dp),
                    tint = if (failedTest) colors.right else colors.streak,
                )
                Column(Modifier.weight(1f)) {
                    Text(
                        stringResource(
                            when {
                                completion.kind == AttemptKind.Lesson -> R.string.guided_result_lesson
                                completion.passed -> R.string.guided_result_passed
                                else -> R.string.guided_result_failed
                            },
                        ),
                        style = MaterialTheme.typography.titleLarge,
                        modifier = Modifier.semantics { heading() },
                    )
                    if (failedTest) {
                        Text(
                            stringResource(R.string.guided_result_failed_hint, percent),
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
            }
            Stat(Icons.Outlined.EmojiEvents, stringResource(R.string.guided_score, completion.score, completion.total))
            Stat(
                Icons.Outlined.LocalFireDepartment,
                stringResource(R.string.guided_xp, completion.xp) + " · " + streakText(completion.stats.streak),
                tint = colors.streak,
            )
            Stat(
                Icons.Outlined.CheckCircle,
                if (completion.wordsAdded == 0) stringResource(R.string.guided_no_words_added)
                else pluralStringResource(R.plurals.guided_words_added, completion.wordsAdded, completion.wordsAdded),
            )
            GoalProgress(completion.stats)
            completion.next?.let { next ->
                Button(onClick = { onPlayNext(StartAttempt(lessonId = next.id)) }, modifier = Modifier.fillMaxWidth()) {
                    Text(stringResource(R.string.guided_next_lesson, next.title), maxLines = 2)
                    Icon(Icons.AutoMirrored.Outlined.ArrowForward, null, Modifier.padding(start = 8.dp))
                }
            }
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                if (completion.wordsAdded > 0) {
                    OutlinedButton(colors = neutralOutlinedButtonColors(), onClick = onReview) { Text(stringResource(R.string.guided_review)) }
                }
                TextButton(colors = neutralTextButtonColors(), onClick = onClose) { Text(stringResource(R.string.guided_back_to_course)) }
            }
        }
        val mistakes = completion.mistakes.orEmpty()
        if (mistakes.isNotEmpty()) {
            SectionCard(stringResource(R.string.guided_mistakes)) {
                mistakes.forEach { mistake ->
                    Column(Modifier.semantics(mergeDescendants = true) {}, verticalArrangement = Arrangement.spacedBy(2.dp)) {
                        Text(mistake.prompt, style = MaterialTheme.typography.bodyLarge, fontWeight = FontWeight.Medium)
                        if (mistake.given.isNotBlank()) {
                            Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                                Text(stringResource(R.string.guided_you_answered), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                Text(mistake.given, style = MaterialTheme.typography.bodyMedium, textDecoration = TextDecoration.LineThrough)
                            }
                        }
                        if (mistake.expected.isNotBlank()) {
                            Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                                Text(stringResource(R.string.guided_right_answer), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                Text(mistake.expected, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.Medium)
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun Stat(icon: androidx.compose.ui.graphics.vector.ImageVector, text: String, tint: androidx.compose.ui.graphics.Color? = null) {
    Surface(shape = MaterialTheme.shapes.medium, color = MaterialTheme.colorScheme.surfaceContainerHigh, modifier = Modifier.fillMaxWidth()) {
        Row(Modifier.padding(horizontal = 12.dp, vertical = 10.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Icon(icon, null, Modifier.size(20.dp), tint = tint ?: MaterialTheme.colorScheme.onSurface)
            Text(text, style = MaterialTheme.typography.bodyMedium)
        }
    }
}

/** Finished offline: the completion waits in the outbox. */
@Composable
private fun Queued(onClose: () -> Unit) {
    Column(Modifier.fillMaxSize().padding(16.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        SectionCard(stringResource(R.string.guided_result_lesson)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Icon(Icons.Outlined.CloudOff, null)
                Text(stringResource(R.string.guided_queued), style = MaterialTheme.typography.bodyMedium)
            }
            Button(onClick = onClose) { Text(stringResource(R.string.guided_back_to_course)) }
        }
    }
}
