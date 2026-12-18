package com.openlingq.app.ui.reader

import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.IntrinsicSize
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.OpenInNew
import androidx.compose.material.icons.automirrored.outlined.VolumeUp
import androidx.compose.material.icons.outlined.Add
import androidx.compose.material.icons.outlined.BookmarkAdd
import androidx.compose.material.icons.outlined.Check
import androidx.compose.material3.AssistChip
import androidx.compose.material3.Button
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.SheetState
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp
import com.openlingq.app.R
import com.openlingq.app.data.Definition
import com.openlingq.app.data.Entry
import com.openlingq.app.data.TermStatus
import com.openlingq.app.data.TermView
import com.openlingq.app.reading.WordStatus
import com.openlingq.app.reading.asWordStatus
import com.openlingq.app.reading.gapOf
import com.openlingq.app.ui.components.Speaker
import com.openlingq.app.ui.components.openInBrowser
import com.openlingq.app.ui.components.statusName
import java.net.URLEncoder
import com.openlingq.app.ui.theme.fieldColors
import com.openlingq.app.ui.theme.neutralAssistChipColors
import com.openlingq.app.ui.theme.neutralOutlinedButtonColors
import com.openlingq.app.ui.theme.neutralTextButtonColors

private fun dictionaries(language: String, text: String): List<Pair<String, String>> {
    val q = URLEncoder.encode(text, "UTF-8").replace("+", "%20")
    return buildList {
        if (language == "ja") add("Jisho" to "https://jisho.org/search/$q")
        if (language == "zh") add("MDBG" to "https://www.mdbg.net/chinese/dictionary?wdqb=$q")
        add("Wiktionary" to "https://en.wiktionary.org/wiki/$q")
        add("Google Translate" to "https://translate.google.com/?sl=$language&tl=en&text=$q")
        add("DeepL" to "https://www.deepl.com/translator#$language/en/$q")
    }
}

/** Everything about the selected word: its status, meaning, root form and definitions. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun WordSheet(
    text: String,
    language: String,
    context: String,
    term: TermView?,
    entry: Entry?,
    speaker: Speaker?,
    sheetState: SheetState,
    onStatus: (WordStatus, WordDraft) -> Unit,
    onSave: (WordDraft) -> Unit,
    onDismiss: (WordDraft) -> Unit,
    onExtend: (() -> Unit)?,
    phrase: String,
    onMine: (translation: String, done: (Boolean) -> Unit) -> Unit,
) {
    var draft by remember(text) { mutableStateOf(WordDraft.of(term)) }
    // A saved change from elsewhere (a lemma link, say) replaces an untouched draft.
    LaunchedEffect(term?.meaning, term?.lemma) { draft = WordDraft.of(term) }
    val status = term?.status?.asWordStatus() ?: WordStatus.New
    val browser = LocalContext.current
    val focus = LocalFocusManager.current

    ModalBottomSheet(
        onDismissRequest = { onDismiss(draft) },
        sheetState = sheetState,
        scrimColor = Color.Black.copy(alpha = 0.12f),
    ) {
        Column(
            Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).padding(horizontal = 24.dp).padding(bottom = 24.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(text, style = MaterialTheme.typography.headlineSmall)
                        if (speaker != null && speaker.speaks(language)) {
                            IconButton(onClick = { speaker.speak(text, language) }) {
                                Icon(Icons.AutoMirrored.Outlined.VolumeUp, stringResource(R.string.listen))
                            }
                        }
                    }
                    term?.lemma?.let {
                        Text(
                            stringResource(R.string.form_of, it),
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
            }

            StatusButtons(status) { chosen ->
                focus.clearFocus()
                onStatus(chosen, draft)
            }

            OutlinedTextField(
                colors = fieldColors(),
                value = draft.meaning,
                onValueChange = { draft = draft.copy(meaning = it) },
                label = { Text(stringResource(R.string.meaning)) },
                placeholder = { Text(stringResource(R.string.meaning_placeholder)) },
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Done),
                keyboardActions = KeyboardActions(onDone = {
                    focus.clearFocus()
                    onSave(draft)
                }),
                minLines = 1,
                maxLines = 4,
                modifier = Modifier.fillMaxWidth(),
            )

            Definitions(entry, term?.lemma ?: entry?.lemma) { definition ->
                val chosen = draft.copy(meaning = definition)
                draft = chosen
                onSave(chosen)
            }

            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                OutlinedTextField(
                    colors = fieldColors(),
                    value = draft.lemma,
                    onValueChange = { draft = draft.copy(lemma = it) },
                    label = { Text(stringResource(R.string.root_form)) },
                    placeholder = { Text(entry?.lemma?.takeIf { it.isNotBlank() } ?: stringResource(R.string.root_form_placeholder)) },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth(),
                )
                val suggested = entry?.lemma?.takeIf { it.isNotBlank() && it != draft.lemma }
                if (suggested != null) {
                    TextButton(colors = neutralTextButtonColors(), onClick = {
                        val linked = draft.copy(lemma = suggested)
                        draft = linked
                        onSave(linked)
                    }) { Text(stringResource(R.string.use_lemma, suggested)) }
                }
            }

            if (context.isNotBlank()) MineSentence(context, phrase, onMine)

            if (onExtend != null) {
                TextButton(colors = neutralTextButtonColors(), onClick = onExtend) {
                    Icon(Icons.Outlined.Add, null)
                    Text(stringResource(R.string.extend_phrase), Modifier.padding(start = 8.dp))
                }
            }

            Row(Modifier.horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                dictionaries(language, text).forEach { (name, url) ->
                    AssistChip(
                        colors = neutralAssistChipColors(),
                        onClick = { openInBrowser(browser, url) },
                        label = { Text(name) },
                        trailingIcon = { Icon(Icons.AutoMirrored.Outlined.OpenInNew, null, Modifier.width(16.dp)) },
                    )
                }
            }
        }
    }
}

@Composable
private fun StatusButtons(current: WordStatus, onChoose: (WordStatus) -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        listOf(
            listOf(WordStatus.New, WordStatus.Learning),
            listOf(WordStatus.Known, WordStatus.Ignored),
        ).forEach { row ->
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                row.forEach { status ->
                    val modifier = Modifier.weight(1f).heightIn(min = 44.dp)
                    if (status == current) {
                        Button(onClick = { onChoose(status) }, modifier = modifier) { Text(statusName(status), maxLines = 1) }
                    } else {
                        OutlinedButton(colors = neutralOutlinedButtonColors(), onClick = { onChoose(status) }, modifier = modifier) { Text(statusName(status), maxLines = 1) }
                    }
                }
            }
        }
    }
}

@Composable
private fun Definitions(entry: Entry?, lemma: String?, onUse: (String) -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
        DefinitionsLabel(stringResource(R.string.dictionary))
        when {
            entry == null -> repeat(2) {
                Surface(
                    color = MaterialTheme.colorScheme.surfaceContainerHigh,
                    shape = MaterialTheme.shapes.extraSmall,
                    modifier = Modifier.fillMaxWidth(if (it == 0) 0.8f else 0.6f).height(16.dp),
                ) {}
            }
            entry.definitions.isEmpty() -> Text(
                stringResource(R.string.no_definitions),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            else -> DefinitionList(entry.definitions, onUse)
        }
    }
    // The root form's definitions, when the word is an inflected form.
    val root = entry?.lemmaDefinitions.orEmpty()
    if (root.isNotEmpty()) {
        Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
            DefinitionsLabel(stringResource(R.string.root_definitions, lemma.orEmpty()))
            DefinitionList(root, onUse)
        }
    }
}

@Composable
private fun DefinitionsLabel(text: String) {
    Text(text, style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
}

/** Up to eight definitions, each tappable to use as the meaning. */
@Composable
private fun DefinitionList(definitions: List<Definition>, onUse: (String) -> Unit) {
    definitions.take(8).forEachIndexed { index, definition ->
        Row(
            Modifier.fillMaxWidth().clickable { onUse(definition.text) }.padding(vertical = 4.dp),
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Text("${index + 1}.", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
            Column {
                definition.partOfSpeech?.takeIf { it.isNotBlank() }?.let {
                    Text(
                        it,
                        style = MaterialTheme.typography.labelSmall,
                        fontStyle = FontStyle.Italic,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
                Text(definition.text, style = MaterialTheme.typography.bodyMedium)
            }
        }
    }
}

private enum class Mining { Idle, Open, Saving, Saved }

/** Step one of sentence mining: save the line the phrase was read in, for reviews that hide the phrase. */
@Composable
private fun MineSentence(context: String, phrase: String, onMine: (String, (Boolean) -> Unit) -> Unit) {
    var mining by remember(context, phrase) { mutableStateOf(Mining.Idle) }
    var translation by remember(context, phrase) { mutableStateOf("") }
    val focus = LocalFocusManager.current
    val save = {
        focus.clearFocus()
        mining = Mining.Saving
        onMine(translation) { saved -> mining = if (saved) Mining.Saved else Mining.Open }
    }
    Row(Modifier.height(IntrinsicSize.Min)) {
        Surface(color = MaterialTheme.colorScheme.outlineVariant, modifier = Modifier.width(2.dp).fillMaxHeight()) {}
        Column(Modifier.padding(start = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            val gap = gapOf(context, phrase)
            Text(
                buildAnnotatedString {
                    if (gap == null) {
                        append(context)
                    } else {
                        append(gap.before)
                        withStyle(SpanStyle(color = MaterialTheme.colorScheme.onSurface, textDecoration = TextDecoration.Underline)) {
                            append(gap.phrase)
                        }
                        append(gap.after)
                    }
                },
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            when (mining) {
                Mining.Idle -> OutlinedButton(colors = neutralOutlinedButtonColors(), onClick = { mining = Mining.Open }) {
                    Icon(Icons.Outlined.BookmarkAdd, null, Modifier.size(18.dp))
                    Text(stringResource(R.string.mine_sentence), Modifier.padding(start = 8.dp))
                }
                Mining.Open, Mining.Saving -> {
                    Text(
                        stringResource(R.string.mine_hint),
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    OutlinedTextField(
                        colors = fieldColors(),
                        value = translation,
                        onValueChange = { translation = it },
                        label = { Text(stringResource(R.string.mine_translation)) },
                        placeholder = { Text(stringResource(R.string.mine_translation_placeholder)) },
                        keyboardOptions = KeyboardOptions(imeAction = ImeAction.Done),
                        keyboardActions = KeyboardActions(onDone = { if (mining == Mining.Open) save() }),
                        maxLines = 3,
                        modifier = Modifier.fillMaxWidth(),
                    )
                    Button(onClick = save, enabled = mining == Mining.Open) { Text(stringResource(R.string.mine_save)) }
                }
                Mining.Saved -> Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    Icon(Icons.Outlined.Check, null, Modifier.size(16.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
                    Text(
                        stringResource(R.string.mine_saved),
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
        }
    }
}
