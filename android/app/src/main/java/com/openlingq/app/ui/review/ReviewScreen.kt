package com.openlingq.app.ui.review

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.InlineTextContent
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.appendInlineContent
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.VolumeUp
import androidx.compose.material.icons.outlined.Celebration
import androidx.compose.material.icons.outlined.Check
import androidx.compose.material.icons.outlined.Delete
import androidx.compose.material.icons.outlined.Style
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.Placeholder
import androidx.compose.ui.text.PlaceholderVerticalAlign
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em
import androidx.lifecycle.compose.LifecycleResumeEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.openlingq.app.R
import com.openlingq.app.data.MinedSentence
import com.openlingq.app.data.Term
import com.openlingq.app.reading.gap
import com.openlingq.app.reading.reviewSentence
import com.openlingq.app.ui.components.EmptyState
import com.openlingq.app.ui.components.ErrorState
import com.openlingq.app.ui.components.Loading
import com.openlingq.app.ui.components.Readable
import com.openlingq.app.ui.components.rememberSpeaker
import com.openlingq.app.ui.theme.LocalWordColors
import com.openlingq.app.ui.theme.fieldColors
import com.openlingq.app.ui.theme.neutralOutlinedButtonColors
import com.openlingq.app.ui.theme.neutralTextButtonColors
import com.openlingq.app.ui.theme.neutralTonalButtonColors
import com.openlingq.app.ui.theme.trackColor

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ReviewScreen(onKeepReading: () -> Unit, model: ReviewViewModel = viewModel()) {
    val state by model.state.collectAsStateWithLifecycle()
    LifecycleResumeEffect(Unit) {
        model.refreshIfIdle()
        onPauseOrDispose { }
    }

    Scaffold(topBar = { TopAppBar(title = { Text(stringResource(R.string.review_title)) }) }) { padding ->
        Box(Modifier.padding(padding).fillMaxSize().imePadding()) {
            val card = state.card
            when {
                state.loading -> Loading()
                state.error != null -> ErrorState(state.error!!, model::load)
                card == null && state.total == 0 -> EmptyState(
                    Icons.Outlined.Style,
                    stringResource(R.string.nothing_due),
                    stringResource(R.string.nothing_due_hint),
                ) { OutlinedButton(colors = neutralOutlinedButtonColors(), onClick = onKeepReading) { Text(stringResource(R.string.review_keep_reading)) } }
                card == null -> EmptyState(
                    Icons.Outlined.Celebration,
                    stringResource(R.string.review_finished),
                    pluralStringResource(R.plurals.review_finished_hint, state.done, state.done),
                ) { Button(onClick = onKeepReading) { Text(stringResource(R.string.review_keep_reading)) } }
                else -> Readable(maxWidth = 560) {
                    Session(
                        state,
                        card,
                        onReveal = model::reveal,
                        onRate = model::rate,
                        onRemoveSentence = model::removeSentence,
                        onAddSentence = model::addSentence,
                    )
                }
            }
        }
    }
}

@Composable
private fun Session(
    state: ReviewState,
    card: Term,
    onReveal: () -> Unit,
    onRate: (Int) -> Unit,
    onRemoveSentence: (Long) -> Unit,
    onAddSentence: (Term, String, (String?) -> Unit) -> Unit,
) {
    val speaker = rememberSpeaker()
    val sentence = card.reviewSentence()
    Column(Modifier.fillMaxSize().padding(16.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            LinearProgressIndicator(
                progress = { if (state.total == 0) 0f else state.done.toFloat() / state.total },
                modifier = Modifier.weight(1f),
                trackColor = trackColor(),
            )
            Text(
                stringResource(R.string.review_progress, state.done, state.total),
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        Card(
            onClick = onReveal,
            enabled = !state.revealed,
            modifier = Modifier.fillMaxWidth().weight(1f),
            colors = CardDefaults.cardColors(
                containerColor = MaterialTheme.colorScheme.surfaceContainerLowest,
                disabledContainerColor = MaterialTheme.colorScheme.surfaceContainerLowest,
                disabledContentColor = MaterialTheme.colorScheme.onSurface,
            ),
            border = BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant),
        ) {
            AnimatedContent(
                targetState = Triple(card.id, sentence?.id, state.revealed),
                transitionSpec = { fadeIn() togetherWith fadeOut() },
                label = "card",
            ) { (_, _, revealed) ->
                if (sentence != null) {
                    Cloze(card, sentence, revealed, onRemove = { onRemoveSentence(sentence.id) }, onAdd = onAddSentence)
                    return@AnimatedContent
                }
                Column(
                    Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(24.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.spacedBy(16.dp, Alignment.CenterVertically),
                ) {
                    if (card.srsReps == 0) {
                        Text(
                            stringResource(R.string.review_new_card),
                            style = MaterialTheme.typography.labelMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(card.text, style = MaterialTheme.typography.displaySmall, textAlign = TextAlign.Center)
                        if (speaker.speaks(card.language)) {
                            IconButton(onClick = { speaker.speak(card.text, card.language) }) {
                                Icon(Icons.AutoMirrored.Outlined.VolumeUp, stringResource(R.string.listen))
                            }
                        }
                    }
                    if (revealed) {
                        Text(
                            card.meaning ?: stringResource(R.string.review_no_meaning),
                            style = MaterialTheme.typography.titleLarge,
                            color = if (card.meaning == null) MaterialTheme.colorScheme.onSurfaceVariant else MaterialTheme.colorScheme.onSurface,
                            textAlign = TextAlign.Center,
                        )
                        card.context?.let { Context(it, card.text) }
                    } else {
                        Text(
                            stringResource(R.string.review_tap_hint),
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
            }
        }
        AnimatedVisibility(visible = state.revealed) {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(
                    stringResource(R.string.review_rate_hint),
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.align(Alignment.CenterHorizontally),
                )
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    val buttonModifier = Modifier.weight(1f).heightIn(min = 48.dp)
                    Button(
                        onClick = { onRate(1) },
                        modifier = buttonModifier,
                        colors = ButtonDefaults.buttonColors(
                            containerColor = MaterialTheme.colorScheme.error,
                            contentColor = MaterialTheme.colorScheme.onError,
                        ),
                    ) { Text(stringResource(R.string.review_again), maxLines = 1) }
                    FilledTonalButton(colors = neutralTonalButtonColors(), onClick = { onRate(2) }, modifier = buttonModifier) {
                        Text(stringResource(R.string.review_hard), maxLines = 1)
                    }
                    Button(onClick = { onRate(3) }, modifier = buttonModifier) { Text(stringResource(R.string.review_good), maxLines = 1) }
                    FilledTonalButton(colors = neutralTonalButtonColors(), onClick = { onRate(4) }, modifier = buttonModifier) {
                        Text(stringResource(R.string.review_easy), maxLines = 1)
                    }
                }
            }
        }
        if (!state.revealed) {
            Button(onClick = onReveal, modifier = Modifier.fillMaxWidth().heightIn(min = 48.dp)) {
                Text(stringResource(if (sentence != null) R.string.review_check else R.string.review_reveal))
            }
        }
    }
}

/** The sentence the word was saved from, with the word highlighted. */
@Composable
private fun Context(context: String, word: String) {
    val highlight = LocalWordColors.current.learning
    val index = context.lowercase().indexOf(word.lowercase())
    Text(
        buildAnnotatedString {
            if (index < 0) {
                append(context)
            } else {
                append(context.substring(0, index))
                withStyle(SpanStyle(background = highlight)) { append(context.substring(index, index + word.length)) }
                append(context.substring(index + word.length))
            }
        },
        style = MaterialTheme.typography.bodyLarge,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        textAlign = TextAlign.Center,
    )
}

/** Steps two and three of sentence mining: recall the hidden phrase, then use it in a sentence of your own. */
@Composable
private fun Cloze(
    card: Term,
    sentence: MinedSentence,
    revealed: Boolean,
    onRemove: () -> Unit,
    onAdd: (Term, String, (String?) -> Unit) -> Unit,
) {
    Column(
        Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(24.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(stringResource(R.string.review_cloze), style = MaterialTheme.typography.titleMedium)
            Text(
                stringResource(R.string.review_cloze_hint),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        GappedSentence(sentence, revealed)
        sentence.translation?.takeIf { it.isNotBlank() }?.let {
            Text(it, style = MaterialTheme.typography.bodyLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        if (revealed) {
            Surface(color = MaterialTheme.colorScheme.surfaceContainerHigh, shape = MaterialTheme.shapes.medium, modifier = Modifier.fillMaxWidth()) {
                Text(
                    buildAnnotatedString {
                        withStyle(SpanStyle(fontWeight = FontWeight.Medium)) { append(card.text) }
                        card.meaning?.let { withStyle(SpanStyle(color = MaterialTheme.colorScheme.onSurfaceVariant)) { append(" · $it") } }
                    },
                    style = MaterialTheme.typography.bodyLarge,
                    modifier = Modifier.padding(horizontal = 12.dp, vertical = 8.dp),
                )
            }
            YourTurn(card, onAdd)
            TextButton(colors = neutralTextButtonColors(), onClick = onRemove) {
                Icon(Icons.Outlined.Delete, null, Modifier.size(18.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
                Text(
                    stringResource(R.string.review_remove_sentence),
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(start = 8.dp),
                )
            }
        }
    }
}

/** The sentence with its phrase hidden behind a line about as long, or highlighted once checked. */
@Composable
private fun GappedSentence(sentence: MinedSentence, revealed: Boolean) {
    val gap = sentence.gap()
    val highlight = LocalWordColors.current.learning
    val line = MaterialTheme.colorScheme.onSurfaceVariant
    val blank = mapOf(
        "gap" to InlineTextContent(
            Placeholder((maxOf(3, gap?.phrase?.length ?: 0) * 0.55f).em, 1.em, PlaceholderVerticalAlign.TextBottom),
        ) {
            Box(
                Modifier.fillMaxSize().drawBehind {
                    val y = size.height - 1.dp.toPx()
                    drawLine(line, Offset(0f, y), Offset(size.width, y), strokeWidth = 2.dp.toPx())
                },
            )
        },
    )
    Text(
        buildAnnotatedString {
            if (gap == null) {
                append(sentence.text)
            } else {
                append(gap.before)
                if (revealed) {
                    withStyle(SpanStyle(background = highlight)) { append(gap.phrase) }
                } else {
                    appendInlineContent("gap", "…")
                }
                append(gap.after)
            }
        },
        inlineContent = blank,
        style = MaterialTheme.typography.headlineSmall,
    )
}

/** Step three: write a new sentence with the phrase, which later reviews ask about too. */
@Composable
private fun YourTurn(card: Term, onAdd: (Term, String, (String?) -> Unit) -> Unit) {
    var text by remember(card.id) { mutableStateOf("") }
    var error by remember(card.id) { mutableStateOf<String?>(null) }
    var sending by remember(card.id) { mutableStateOf(false) }
    var added by remember(card.id) { mutableStateOf(false) }
    val focus = LocalFocusManager.current
    if (added) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            Icon(Icons.Outlined.Check, null, Modifier.size(18.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
            Text(stringResource(R.string.review_added), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        return
    }
    val add = {
        focus.clearFocus()
        sending = true
        error = null
        onAdd(card, text) { problem ->
            sending = false
            error = problem
            added = problem == null
        }
    }
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(stringResource(R.string.review_your_turn), style = MaterialTheme.typography.titleSmall)
            Text(
                stringResource(R.string.review_your_turn_hint, card.text),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            OutlinedTextField(
                colors = fieldColors(),
                value = text,
                onValueChange = {
                    text = it
                    error = null
                },
                placeholder = { Text(stringResource(R.string.review_your_sentence)) },
                isError = error != null,
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Done),
                keyboardActions = KeyboardActions(onDone = { if (text.isNotBlank() && !sending) add() }),
                singleLine = true,
                modifier = Modifier.weight(1f),
            )
            OutlinedButton(colors = neutralOutlinedButtonColors(), onClick = add, enabled = text.isNotBlank() && !sending) {
                Text(stringResource(R.string.review_add_sentence))
            }
        }
        error?.let { Text(it, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.error) }
    }
}
