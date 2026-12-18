package com.openlingq.app.ui.guided

import android.Manifest
import android.content.pm.PackageManager
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.ArrowForward
import androidx.compose.material.icons.automirrored.outlined.VolumeUp
import androidx.compose.material.icons.outlined.CheckCircle
import androidx.compose.material.icons.outlined.Close
import androidx.compose.material.icons.outlined.ErrorOutline
import androidx.compose.material.icons.outlined.ExpandLess
import androidx.compose.material.icons.outlined.ExpandMore
import androidx.compose.material.icons.outlined.Mic
import androidx.compose.material.icons.outlined.SlowMotionVideo
import androidx.compose.material.icons.outlined.Stop
import androidx.compose.material.icons.outlined.WarningAmber
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.intl.LocaleList
import androidx.compose.ui.unit.dp
import androidx.core.content.ContextCompat
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.openlingq.app.R
import com.openlingq.app.data.AnswerResult
import com.openlingq.app.data.Attempt
import com.openlingq.app.data.DesertAntSettings
import com.openlingq.app.data.Exercise
import com.openlingq.app.data.ExerciseType
import com.openlingq.app.data.Gloss
import com.openlingq.app.data.SessionState
import com.openlingq.app.data.Verdict
import com.openlingq.app.ondevice.OnDeviceModels
import com.openlingq.app.ondevice.Recorder
import com.openlingq.app.speech.Voice
import com.openlingq.app.ui.components.KeyShortcuts
import com.openlingq.app.ui.components.SectionCard
import com.openlingq.app.ui.components.appContainer
import com.openlingq.app.ui.components.digitIndex
import com.openlingq.app.ui.components.isEnter
import com.openlingq.app.ui.components.userMessage
import com.openlingq.app.ui.theme.fieldColors
import com.openlingq.app.ui.theme.neutralOutlinedButtonColors
import com.openlingq.app.ui.theme.neutralTextButtonColors
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.launch

/** One exercise: the question, the answer being made, then the verdict. */
@Composable
fun ExerciseCard(
    exercise: Exercise,
    attempt: Attempt,
    position: String,
    result: AnswerResult?,
    sending: Boolean,
    failure: Throwable?,
    voice: Voice,
    onAnswer: (String) -> Unit,
    onMatched: (List<Pair<String, String>>, Int) -> Unit,
    onSkip: () -> Unit,
    onNext: () -> Unit,
) {
    val context = LocalContext.current
    var draft by remember { mutableStateOf<String?>(null) }
    val enabled = result == null && !sending
    val next = remember { FocusRequester() }
    LaunchedEffect(result) { if (result != null) runCatching { next.requestFocus() } }
    val check: () -> Unit = { draft?.takeIf { it.isNotBlank() && enabled }?.let(onAnswer) }
    // With a hardware keyboard: Enter checks, then goes on; 1 to 6 pick a choice.
    var picked by remember { mutableStateOf<Int?>(null) }
    val choices = exercise.choices.orEmpty()
    val picksChoice = choices.isNotEmpty() && (exercise.type != ExerciseType.Listen || exercise.picks)
    KeyShortcuts { key ->
        val digit = digitIndex(key)
        when {
            isEnter(key) && result != null -> onNext
            isEnter(key) && draft != null && enabled -> check
            picksChoice && enabled && digit in choices.indices -> {
                {
                    picked = digit
                    draft = choices[digit]
                }
            }
            else -> null
        }
    }

    Column(
        Modifier.fillMaxSize().verticalScroll(rememberScrollState()),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        SectionCard(null, Modifier.semantics { contentDescription = position }) {
            Text(
                instruction(exercise, voice),
                style = MaterialTheme.typography.titleMedium,
                modifier = Modifier.semantics { heading() },
            )
            val body = BodyProps(exercise, attempt, enabled, result, voice, onDraft = { draft = it }, onSubmit = { onAnswer(it) })
            when (exercise.type) {
                ExerciseType.Choose -> {
                    Prompt(exercise, attempt.course.language, voice)
                    Choices(choices, exercise.answerLanguage, picked, result, enabled) { index -> picked = index; draft = choices[index] }
                }
                ExerciseType.Translate -> {
                    Prompt(exercise, attempt.course.language, voice)
                    TypedAnswer(body, exercise.answerLanguage, check)
                }
                ExerciseType.Build -> {
                    Prompt(exercise, attempt.course.language, voice)
                    Tiles(body)
                }
                ExerciseType.Match -> Match(exercise, attempt, enabled, onMatched)
                ExerciseType.Gap -> Gap(body, picked, { index -> picked = index; draft = choices[index] }, check)
                ExerciseType.Listen -> Listen(body, picked, { index -> picked = index; draft = choices[index] }, check)
                ExerciseType.Speak -> Speak(body)
            }
            if (failure != null) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    Icon(Icons.Outlined.ErrorOutline, null, Modifier.size(18.dp), tint = MaterialTheme.colorScheme.error)
                    Text(
                        failure.userMessage(context),
                        color = MaterialTheme.colorScheme.error,
                        style = MaterialTheme.typography.bodyMedium,
                        modifier = Modifier.semantics { liveRegion = LiveRegionMode.Assertive },
                    )
                }
            }
            if (result != null) Feedback(result)
        }
        if (result != null) {
            Button(onClick = onNext, modifier = Modifier.fillMaxWidth().focusRequester(next).testTag("next")) {
                Text(stringResource(R.string.guided_next))
                Icon(Icons.AutoMirrored.Outlined.ArrowForward, null, Modifier.padding(start = 8.dp))
            }
        } else {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                if (exercise.skippable) {
                    TextButton(colors = neutralTextButtonColors(), enabled = !sending, onClick = onSkip) {
                        Text(stringResource(if (exercise.type == ExerciseType.Listen) R.string.guided_cant_listen else R.string.guided_cant_speak))
                    }
                }
                if (exercise.type != ExerciseType.Match) {
                    Button(onClick = { check() }, enabled = enabled && !draft.isNullOrBlank(), modifier = Modifier.weight(1f).testTag("check")) {
                        if (sending) {
                            CircularProgressIndicator(Modifier.size(16.dp), strokeWidth = 2.dp)
                            Text(" ")
                        }
                        Text(stringResource(R.string.guided_check))
                    }
                }
            }
        }
    }
}

private class BodyProps(
    val exercise: Exercise,
    val attempt: Attempt,
    val enabled: Boolean,
    val result: AnswerResult?,
    val voice: Voice,
    val onDraft: (String?) -> Unit,
    val onSubmit: (String) -> Unit,
)

@Composable
private fun instruction(exercise: Exercise, voice: Voice): String {
    val language = languageInSentence(exercise.answerLanguage)
    return when (exercise.type) {
        ExerciseType.Choose -> stringResource(R.string.guided_do_choose)
        ExerciseType.Translate -> stringResource(R.string.guided_do_translate, language)
        ExerciseType.Build -> stringResource(R.string.guided_do_build, language)
        ExerciseType.Match -> stringResource(R.string.guided_do_match)
        ExerciseType.Gap -> stringResource(if (exercise.choices.isNullOrEmpty()) R.string.guided_do_gap else R.string.guided_do_gap_choose)
        ExerciseType.Listen -> when {
            !voice.speaks(exercise.promptLanguage) && exercise.picks -> stringResource(R.string.guided_do_listen_pick_text)
            !voice.speaks(exercise.promptLanguage) -> stringResource(R.string.guided_do_translate, languageInSentence(exercise.promptLanguage))
            exercise.picks -> stringResource(R.string.guided_do_listen_pick)
            else -> stringResource(R.string.guided_do_listen_type)
        }
        ExerciseType.Speak -> stringResource(R.string.guided_do_speak)
    }
}

/** A speaker button for a word or sentence in [language], when a voice speaks it. */
@Composable
fun ListenIcon(text: String, language: String, voice: Voice) {
    if (!voice.speaks(language)) return
    IconButton(onClick = { voice.speak(text, language) }) {
        Icon(Icons.AutoMirrored.Outlined.VolumeUp, stringResource(R.string.guided_listen_to, text))
    }
}

@Composable
private fun Prompt(exercise: Exercise, courseLanguage: String, voice: Voice) {
    val target = exercise.promptLanguage == courseLanguage
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            if (target) ListenIcon(exercise.prompt, exercise.promptLanguage, voice)
            Text(exercise.prompt, style = MaterialTheme.typography.headlineSmall, modifier = Modifier.weight(1f))
        }
        if (target) Glossary(exercise.words)
    }
}

/** The meanings of the words in a target-language text, folded away until asked for. */
@Composable
private fun Glossary(words: List<Gloss>?) {
    if (words.isNullOrEmpty()) return
    var open by remember { mutableStateOf(false) }
    Column {
        TextButton(colors = neutralTextButtonColors(), onClick = { open = !open }) {
            Text(stringResource(R.string.guided_glossary))
            Icon(if (open) Icons.Outlined.ExpandLess else Icons.Outlined.ExpandMore, null, Modifier.padding(start = 4.dp))
        }
        if (open) {
            Column(Modifier.padding(horizontal = 12.dp), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                words.forEach { word ->
                    Row(Modifier.semantics(mergeDescendants = true) {}, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                        Text(word.text, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.Medium)
                        Text(word.gloss, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
            }
        }
    }
}

/** Pick one answer. A wrong pick says so in words and with an icon, not by colour alone. */
@Composable
private fun Choices(
    choices: List<String>,
    language: String,
    picked: Int?,
    result: AnswerResult?,
    enabled: Boolean,
    onPick: (Int) -> Unit,
) {
    val colors = guidedColors()
    Column(Modifier.selectableGroup(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        choices.forEachIndexed { index, choice ->
            val chosen = picked == index
            val wrong = chosen && result?.verdict == Verdict.Wrong
            val right = chosen && result?.verdict?.right == true
            val border = when {
                wrong -> MaterialTheme.colorScheme.error
                right -> colors.right
                chosen -> MaterialTheme.colorScheme.primary
                else -> MaterialTheme.colorScheme.outlineVariant
            }
            Surface(
                shape = MaterialTheme.shapes.medium,
                color = if (chosen) MaterialTheme.colorScheme.primaryContainer.copy(alpha = 0.35f) else MaterialTheme.colorScheme.surface,
                border = BorderStroke(if (chosen) 2.dp else 1.dp, border),
                modifier = Modifier.fillMaxWidth().heightIn(min = 48.dp).selectable(
                    selected = chosen,
                    enabled = enabled,
                    role = Role.RadioButton,
                    onClick = { onPick(index) },
                ).testTag("choice"),
            ) {
                Row(Modifier.padding(horizontal = 12.dp, vertical = 12.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    Surface(
                        shape = MaterialTheme.shapes.extraSmall,
                        border = BorderStroke(1.dp, MaterialTheme.colorScheme.outline),
                        color = Color.Transparent,
                        modifier = Modifier.clearAndSetSemantics { },
                    ) {
                        Text("${index + 1}", style = MaterialTheme.typography.labelMedium, modifier = Modifier.padding(horizontal = 6.dp, vertical = 1.dp))
                    }
                    Text(choice, style = MaterialTheme.typography.bodyLarge, modifier = Modifier.weight(1f))
                    when {
                        wrong -> Icon(Icons.Outlined.Close, null, tint = MaterialTheme.colorScheme.error)
                        right -> Icon(Icons.Outlined.CheckCircle, null, tint = colors.right)
                    }
                }
            }
        }
    }
}

@Composable
private fun TypedAnswer(props: BodyProps, language: String, onDone: () -> Unit) {
    var text by rememberSaveable { mutableStateOf("") }
    val focus = remember { FocusRequester() }
    LaunchedEffect(Unit) { runCatching { focus.requestFocus() } }
    OutlinedTextField(
        value = text,
        onValueChange = {
            // A line break is Enter on a hardware keyboard: it checks the answer.
            text = it.replace("\n", "")
            props.onDraft(text.takeIf { value -> value.isNotBlank() })
            if ('\n' in it) onDone()
        },
        enabled = props.enabled,
        label = { Text(stringResource(R.string.guided_type_answer)) },
        placeholder = { Text(stringResource(R.string.guided_type_in, languageInSentence(language))) },
        singleLine = false,
        maxLines = 4,
        keyboardOptions = KeyboardOptions(
            capitalization = KeyboardCapitalization.None,
            autoCorrectEnabled = false,
            imeAction = ImeAction.Done,
            hintLocales = LocaleList(language),
        ),
        keyboardActions = KeyboardActions(onDone = { onDone() }),
        colors = fieldColors(),
        modifier = Modifier.fillMaxWidth().focusRequester(focus).testTag("answer"),
    )
}

/** Builds a sentence from tiles: a tile moves to the sentence, and back. */
@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun Tiles(props: BodyProps) {
    var bank by remember { mutableStateOf(WordBank(props.exercise.tiles.orEmpty())) }
    fun update(next: WordBank) {
        bank = next
        props.onDraft(next.sentence.takeIf { it.isNotBlank() })
    }
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text(stringResource(R.string.guided_your_sentence), style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Surface(
            shape = MaterialTheme.shapes.medium,
            border = BorderStroke(1.dp, MaterialTheme.colorScheme.outline),
            color = Color.Transparent,
            modifier = Modifier.fillMaxWidth().heightIn(min = 56.dp),
        ) {
            FlowRow(Modifier.padding(8.dp), horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                if (bank.chosen.isEmpty()) {
                    Text(
                        stringResource(R.string.guided_empty_sentence),
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.padding(8.dp),
                    )
                }
                bank.chosen.forEachIndexed { at, index ->
                    val word = bank.tiles[index]
                    val label = stringResource(R.string.guided_remove, word)
                    FilledTonalButton(
                        onClick = { update(bank.removeAt(at)) },
                        enabled = props.enabled,
                        modifier = Modifier.semantics { contentDescription = label },
                    ) { Text(word) }
                }
            }
        }
        Text(stringResource(R.string.guided_word_bank), style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            bank.tiles.forEachIndexed { index, tile ->
                val used = index in bank.chosen
                val label = stringResource(R.string.guided_add, tile)
                OutlinedButton(
                    onClick = { update(bank.add(index)) },
                    enabled = props.enabled && !used,
                    colors = neutralOutlinedButtonColors(),
                    modifier = Modifier.semantics { contentDescription = label }.testTag("tile"),
                ) {
                    // A used tile keeps its place, so the others don't move under the finger.
                    Text(tile, color = if (used) Color.Transparent else Color.Unspecified)
                }
            }
        }
    }
}

/** Pick a word, then its meaning, in either order. */
@Composable
private fun Match(exercise: Exercise, attempt: Attempt, enabled: Boolean, onMatched: (List<Pair<String, String>>, Int) -> Unit) {
    val pairs = remember(exercise.id) { exercise.pairs.orEmpty().filter { it.size == 2 }.map { it[0] to it[1] } }
    val left = remember(exercise.id) { stableShuffle(pairs.map { it.first }, exercise.id) }
    val right = remember(exercise.id) { stableShuffle(pairs.map { it.second }, exercise.id * 7 + 3) }
    var board by remember(exercise.id) { mutableStateOf(MatchBoard(pairs)) }
    val colors = guidedColors()

    fun choose(side: Side, text: String) {
        val next = board.choose(side, text)
        board = next
        if (next.done && enabled) onMatched(next.matched, next.mistakes)
    }

    @Composable
    fun Column(side: Side, items: List<String>, title: String, modifier: Modifier) {
        Column(modifier, verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(title, style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
            items.forEach { text ->
                val done = board.isMatched(side, text)
                val active = board.selected == side to text
                val state = when {
                    done -> stringResource(R.string.guided_matched)
                    active -> stringResource(R.string.guided_selected)
                    else -> ""
                }
                Surface(
                    shape = MaterialTheme.shapes.medium,
                    color = if (active) MaterialTheme.colorScheme.primaryContainer.copy(alpha = 0.5f) else MaterialTheme.colorScheme.surface,
                    border = BorderStroke(
                        if (active) 2.dp else 1.dp,
                        when {
                            active -> MaterialTheme.colorScheme.primary
                            done -> colors.right.copy(alpha = 0.6f)
                            else -> MaterialTheme.colorScheme.outlineVariant
                        },
                    ),
                    modifier = Modifier.fillMaxWidth().heightIn(min = 48.dp).selectable(
                        selected = active,
                        enabled = enabled && !done,
                        role = Role.Button,
                        onClick = { choose(side, text) },
                    ).semantics {
                        selected = active
                        if (state.isNotEmpty()) stateDescription = state
                    }.testTag(if (side == Side.Word) "match-word" else "match-meaning"),
                ) {
                    Row(Modifier.padding(horizontal = 12.dp, vertical = 10.dp), verticalAlignment = Alignment.CenterVertically) {
                        Text(
                            text,
                            style = MaterialTheme.typography.bodyLarge,
                            color = if (done) MaterialTheme.colorScheme.onSurfaceVariant else MaterialTheme.colorScheme.onSurface,
                            modifier = Modifier.weight(1f),
                        )
                        if (done) Icon(Icons.Outlined.CheckCircle, null, Modifier.size(18.dp), tint = colors.right)
                    }
                }
            }
        }
    }

    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Column(Side.Word, left, stringResource(R.string.guided_match_left, languageInSentence(attempt.course.language)), Modifier.weight(1f))
            Column(Side.Meaning, right, stringResource(R.string.guided_match_right), Modifier.weight(1f))
        }
        val miss = board.miss
        Text(
            if (miss != null) stringResource(R.string.guided_miss, miss.first, miss.second) else "",
            color = MaterialTheme.colorScheme.error,
            style = MaterialTheme.typography.bodyMedium,
            modifier = Modifier.semantics { liveRegion = LiveRegionMode.Assertive },
        )
    }
}

/** A sentence with a gap, to type into or to fill from choices. */
@Composable
private fun Gap(props: BodyProps, picked: Int?, onPick: (Int) -> Unit, onDone: () -> Unit) {
    val exercise = props.exercise
    val (before, after) = splitGap(exercise.text)
    val choices = exercise.choices.orEmpty()
    val filled = picked?.let { choices.getOrNull(it) }
    val blank = filled ?: "_____"
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(
            "$before$blank$after".trim(),
            style = MaterialTheme.typography.headlineSmall,
            modifier = Modifier.semantics {
                contentDescription = "${before.trim()} … ${after.trim()}".trim() + (filled?.let { ", $it" } ?: "")
            },
        )
        if (exercise.translation.isNotBlank()) {
            Text(exercise.translation, style = MaterialTheme.typography.bodyLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        Glossary(exercise.words)
        if (choices.isNotEmpty()) {
            Choices(choices, exercise.promptLanguage, picked, props.result, props.enabled, onPick)
        } else {
            TypedAnswer(props, exercise.promptLanguage, onDone)
        }
    }
}

/**
 * Hear a sentence, then pick it or type it. Without a voice for the language
 * the meaning stands in for the sound, so the exercise still teaches.
 */
@Composable
private fun Listen(props: BodyProps, picked: Int?, onPick: (Int) -> Unit, onDone: () -> Unit) {
    val exercise = props.exercise
    val language = exercise.promptLanguage
    val voice = props.voice
    val speaks = voice.speaks(language)
    LaunchedEffect(exercise.id, speaks) { if (speaks) voice.speak(exercise.text, language) }
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        if (speaks) {
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                FilledTonalButton(onClick = { voice.speak(exercise.text, language) }, modifier = Modifier.testTag("listen")) {
                    Icon(Icons.AutoMirrored.Outlined.VolumeUp, null, Modifier.size(18.dp))
                    Text(stringResource(R.string.guided_listen), Modifier.padding(start = 8.dp))
                }
                OutlinedButton(colors = neutralOutlinedButtonColors(), onClick = { voice.speak(exercise.text, language, slowly = true) }) {
                    Icon(Icons.Outlined.SlowMotionVideo, null, Modifier.size(18.dp))
                    Text(stringResource(R.string.guided_listen_slowly), Modifier.padding(start = 8.dp))
                }
            }
        } else {
            Text(exercise.translation, style = MaterialTheme.typography.headlineSmall)
            Text(stringResource(R.string.guided_no_voice), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        if (exercise.picks) {
            Choices(exercise.choices.orEmpty(), language, picked, props.result, props.enabled, onPick)
        } else {
            TypedAnswer(props, language, onDone)
        }
    }
}

private sealed interface Mic {
    data object Idle : Mic
    data object Recording : Mic
    data object Downloading : Mic
    data object Transcribing : Mic
    data class Heard(val text: String) : Mic
    data object Failed : Mic
    data object Denied : Mic
}

/**
 * Say the sentence: it is recorded and transcribed on the device with Voz,
 * then checked on the server like a typed answer. Where Voz can't run, the
 * exercise can only be skipped.
 */
@Composable
private fun Speak(props: BodyProps) {
    val exercise = props.exercise
    val language = exercise.promptLanguage
    val container = appContainer()
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val session by container.session.state.collectAsStateWithLifecycle()
    val desertant = (session as? SessionState.SignedIn)?.session?.instance?.desertant ?: DesertAntSettings()
    val available = container.onDevice.canTranscribe(language, desertant)
    var state by remember { mutableStateOf<Mic>(Mic.Idle) }
    val recorder = remember { Recorder() }

    fun record() {
        state = Mic.Recording
        scope.launch {
            try {
                @Suppress("MissingPermission")
                val samples = recorder.record()
                state = Mic.Transcribing
                val heard = container.onDevice.transcribeSpeech(samples, desertant) { state = Mic.Downloading }
                state = if (heard.isBlank()) Mic.Failed else Mic.Heard(heard)
                props.onDraft(heard.takeIf { it.isNotBlank() })
            } catch (e: CancellationException) {
                throw e
            } catch (_: Throwable) {
                // No microphone, a device Voz doesn't run on, no network for the first download.
                state = Mic.Failed
            }
        }
    }
    val permission = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        if (granted) record() else state = Mic.Denied
    }

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            ListenIcon(exercise.text, language, props.voice)
            Text(exercise.text, style = MaterialTheme.typography.headlineSmall, modifier = Modifier.weight(1f))
        }
        if (exercise.translation.isNotBlank()) {
            Text(exercise.translation, style = MaterialTheme.typography.bodyLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        Glossary(exercise.words)
        if (!available) {
            Text(stringResource(R.string.guided_speak_unavailable), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
            return@Column
        }
        if (state == Mic.Recording) {
            Button(
                onClick = { recorder.stop() },
                colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.error, contentColor = MaterialTheme.colorScheme.onError),
            ) {
                Icon(Icons.Outlined.Stop, null, Modifier.size(18.dp))
                Text(stringResource(R.string.guided_stop), Modifier.padding(start = 8.dp))
            }
        } else {
            OutlinedButton(
                colors = neutralOutlinedButtonColors(),
                enabled = props.enabled && state != Mic.Downloading && state != Mic.Transcribing,
                onClick = {
                    if (ContextCompat.checkSelfPermission(context, Manifest.permission.RECORD_AUDIO) == PackageManager.PERMISSION_GRANTED) record()
                    else permission.launch(Manifest.permission.RECORD_AUDIO)
                },
            ) {
                Icon(Icons.Outlined.Mic, null, Modifier.size(18.dp))
                Text(stringResource(R.string.guided_record), Modifier.padding(start = 8.dp))
            }
        }
        val status = when (val now = state) {
            Mic.Downloading -> stringResource(R.string.guided_downloading, OnDeviceModels.VOZ_DOWNLOAD_MB)
            Mic.Transcribing -> stringResource(R.string.guided_transcribing)
            is Mic.Heard -> stringResource(R.string.guided_heard, now.text)
            Mic.Failed -> stringResource(R.string.guided_speak_failed)
            Mic.Denied -> stringResource(R.string.guided_mic_denied)
            else -> ""
        }
        if (status.isNotEmpty()) {
            Text(
                status,
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite },
            )
        }
    }
}

/** The verdict, in words and with an icon as well as a colour. */
@Composable
private fun Feedback(result: AnswerResult) {
    val colors = guidedColors()
    val right = result.verdict.right
    val tint = when {
        right -> colors.right
        result.verdict == Verdict.Wrong -> MaterialTheme.colorScheme.error
        else -> MaterialTheme.colorScheme.onSurfaceVariant
    }
    val note = noteOf(result.note)
    val showExpected = result.expected.isNotBlank() && (result.verdict != Verdict.Correct || note != Note.None)
    Surface(
        shape = MaterialTheme.shapes.medium,
        color = tint.copy(alpha = 0.10f),
        border = BorderStroke(1.dp, tint.copy(alpha = 0.4f)),
        modifier = Modifier.fillMaxWidth().semantics(mergeDescendants = true) { liveRegion = LiveRegionMode.Polite }.testTag("feedback"),
    ) {
        Row(Modifier.padding(12.dp), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Icon(
                when {
                    right -> Icons.Outlined.CheckCircle
                    result.verdict == Verdict.Wrong -> Icons.Outlined.WarningAmber
                    else -> Icons.AutoMirrored.Outlined.ArrowForward
                },
                null,
                tint = tint,
            )
            Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text(
                    stringResource(
                        when (result.verdict) {
                            Verdict.Correct, Verdict.NearMiss -> R.string.guided_correct
                            Verdict.Wrong -> R.string.guided_wrong
                            Verdict.Skipped -> R.string.guided_skipped
                        },
                    ),
                    style = MaterialTheme.typography.titleMedium,
                )
                val noteText = when (note) {
                    Note.Accent -> R.string.guided_note_accent
                    Note.Typo -> R.string.guided_note_typo
                    Note.Spelling -> R.string.guided_note_spelling
                    Note.Speech -> R.string.guided_note_speech
                    Note.Match -> R.string.guided_note_match
                    Note.None -> null
                }
                if (noteText != null) Text(stringResource(noteText), style = MaterialTheme.typography.bodyMedium)
                if (showExpected) {
                    Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                        if (note == Note.None) {
                            Text(stringResource(R.string.guided_right_answer), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                        Text(result.expected, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.Medium)
                    }
                }
                if (result.retry) {
                    Text(stringResource(R.string.guided_comes_back), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                }
            }
        }
    }
}
