package com.openlingq.app.ui.library

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.ArrowBack
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ExposedDropdownMenuBox
import androidx.compose.material3.ExposedDropdownMenuDefaults
import androidx.compose.material3.ExposedDropdownMenuAnchorType
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.openlingq.app.R
import com.openlingq.app.data.Lesson
import com.openlingq.app.data.LessonStatus
import com.openlingq.app.data.SessionState
import com.openlingq.app.ui.components.Readable
import com.openlingq.app.ui.components.appContainer
import com.openlingq.app.ui.components.userMessage
import com.openlingq.app.ui.settings.appLocale
import com.openlingq.app.ui.settings.languageName
import com.openlingq.app.ui.theme.fieldColors
import kotlinx.coroutines.launch

private enum class Source(val tab: Int, val description: Int, val submit: Int) {
    Text(R.string.import_tab_text, R.string.import_text_description, R.string.import_submit_text),
    Article(R.string.import_tab_article, R.string.import_article_description, R.string.import_submit_article),
    YouTube(R.string.import_tab_youtube, R.string.import_youtube_description, R.string.import_submit_video),
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ImportScreen(onBack: () -> Unit, onCreated: (lessonId: Long, ready: Boolean) -> Unit) {
    val container = appContainer()
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val session by container.session.state.collectAsStateWithLifecycle()
    val signedIn = (session as? SessionState.SignedIn)?.session
    val languages = signedIn?.instance?.languages.orEmpty()

    var source by rememberSaveable { mutableStateOf(Source.Text) }
    var language by rememberSaveable { mutableStateOf(signedIn?.user?.studyLanguage.orEmpty()) }
    var title by rememberSaveable { mutableStateOf("") }
    var text by rememberSaveable { mutableStateOf("") }
    var articleUrl by rememberSaveable { mutableStateOf("") }
    var videoUrl by rememberSaveable { mutableStateOf("") }
    val url = if (source == Source.YouTube) videoUrl else articleUrl
    var busy by rememberSaveable { mutableStateOf(false) }
    var error by rememberSaveable { mutableStateOf<String?>(null) }

    val canSubmit = !busy && language.isNotBlank() && when (source) {
        Source.Text -> text.isNotBlank()
        else -> url.isNotBlank()
    }

    fun submit() {
        busy = true
        error = null
        scope.launch {
            try {
                val lesson: Lesson = when (source) {
                    // A pasted text needs a title; its first line makes a fair one.
                    Source.Text -> container.learning.createLesson(
                        title.ifBlank { text.trim().lineSequence().first().take(80) },
                        language,
                        text,
                    )
                    Source.Article -> container.learning.importArticle(url, language)
                    Source.YouTube -> container.learning.importVideo(url, language)
                }
                onCreated(lesson.id, lesson.status == LessonStatus.Ready)
            } catch (e: Exception) {
                error = e.userMessage(context)
                busy = false
            }
        }
    }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.import_title)) },
                navigationIcon = {
                    IconButton(onClick = onBack) { Icon(Icons.AutoMirrored.Outlined.ArrowBack, stringResource(R.string.back)) }
                },
            )
        },
    ) { padding ->
        Readable(Modifier.padding(padding).fillMaxSize().imePadding()) {
            Column(
                Modifier.verticalScroll(rememberScrollState()).padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(16.dp),
            ) {
                SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth()) {
                    Source.entries.forEachIndexed { index, item ->
                        SegmentedButton(
                            selected = source == item,
                            onClick = {
                                source = item
                                error = null
                            },
                            shape = SegmentedButtonDefaults.itemShape(index, Source.entries.size),
                        ) { Text(stringResource(item.tab), maxLines = 1) }
                    }
                }
                Text(
                    stringResource(source.description),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )

                if (languages.isNotEmpty()) LanguageField(languages, language) { language = it }

                when (source) {
                    Source.Text -> {
                        OutlinedTextField(
                            colors = fieldColors(),
                            value = title,
                            onValueChange = { title = it },
                            label = { Text(stringResource(R.string.import_title_label)) },
                            singleLine = true,
                            keyboardOptions = KeyboardOptions(imeAction = ImeAction.Next),
                            modifier = Modifier.fillMaxWidth(),
                        )
                        OutlinedTextField(
                            colors = fieldColors(),
                            value = text,
                            onValueChange = { text = it },
                            label = { Text(stringResource(R.string.import_text_label)) },
                            supportingText = { Text(stringResource(R.string.import_text_hint)) },
                            minLines = 8,
                            modifier = Modifier.fillMaxWidth().heightIn(min = 200.dp),
                        )
                    }
                    Source.Article, Source.YouTube -> OutlinedTextField(
                        colors = fieldColors(),
                        value = url,
                        onValueChange = { if (source == Source.YouTube) videoUrl = it else articleUrl = it },
                        label = {
                            Text(stringResource(if (source == Source.Article) R.string.import_url_label else R.string.import_video_label))
                        },
                        placeholder = {
                            Text(if (source == Source.Article) "https://" else "https://www.youtube.com/watch?v=…")
                        },
                        supportingText = if (source == Source.YouTube) {
                            { Text(stringResource(R.string.import_youtube_footer)) }
                        } else null,
                        singleLine = true,
                        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, autoCorrectEnabled = false),
                        modifier = Modifier.fillMaxWidth(),
                    )
                }

                if (error != null) Text(error!!, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodyMedium)

                Button(onClick = ::submit, enabled = canSubmit, modifier = Modifier.fillMaxWidth()) {
                    if (busy) {
                        CircularProgressIndicator(Modifier.padding(end = 8.dp).heightIn(max = 18.dp), strokeWidth = 2.dp)
                    }
                    Text(stringResource(source.submit))
                }
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun LanguageField(languages: List<com.openlingq.app.data.Language>, selected: String, onSelect: (String) -> Unit) {
    var expanded by rememberSaveable { mutableStateOf(false) }
    val locale = appLocale()
    val named = languages.map { it to languageName(it.code, it.name, locale) }.sortedBy { it.second }
    ExposedDropdownMenuBox(expanded = expanded, onExpandedChange = { expanded = it }) {
        OutlinedTextField(
            colors = fieldColors(),
            value = named.firstOrNull { it.first.code == selected }?.second ?: selected,
            onValueChange = {},
            readOnly = true,
            label = { Text(stringResource(R.string.import_language_label)) },
            trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded) },
            modifier = Modifier.fillMaxWidth().menuAnchor(ExposedDropdownMenuAnchorType.PrimaryNotEditable),
        )
        DropdownMenu(expanded = expanded, onDismissRequest = { expanded = false }, modifier = Modifier.exposedDropdownSize()) {
            named.forEach { (language, name) ->
                DropdownMenuItem(
                    text = { Text(name) },
                    onClick = {
                        onSelect(language.code)
                        expanded = false
                    },
                )
            }
        }
    }
}
