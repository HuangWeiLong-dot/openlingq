package com.openlingq.app.ui.library

import android.net.Uri
import android.util.Log
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.size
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
import androidx.compose.material.icons.outlined.AudioFile
import androidx.compose.material.icons.outlined.AutoAwesome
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
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Surface
import androidx.compose.material3.TextButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.openlingq.app.R
import com.openlingq.app.data.DesertAntSettings
import com.openlingq.app.data.Lesson
import com.openlingq.app.data.LessonStatus
import com.openlingq.app.data.SessionState
import com.openlingq.app.ui.components.Readable
import com.openlingq.app.ui.components.appContainer
import com.openlingq.app.ui.components.userMessage
import com.openlingq.app.ui.settings.appLocale
import com.openlingq.app.ui.settings.languageName
import com.openlingq.app.ondevice.AudioDecoder
import com.openlingq.app.ondevice.OnDeviceModels
import com.openlingq.app.ondevice.PickedAudio
import com.openlingq.app.ui.theme.fieldColors
import com.openlingq.app.ui.theme.neutralOutlinedButtonColors
import kotlin.coroutines.cancellation.CancellationException
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

private enum class Source(val tab: Int, val description: Int, val submit: Int) {
    Text(R.string.import_tab_text, R.string.import_text_description, R.string.import_submit_text),
    Article(R.string.import_tab_article, R.string.import_article_description, R.string.import_submit_article),
    YouTube(R.string.import_tab_youtube, R.string.import_youtube_description, R.string.import_submit_video),
    Audio(R.string.import_tab_audio, R.string.import_audio_description, R.string.import_submit_audio),
}

/** Where an audio import is: Voz's steps on the phone, then the upload. */
private enum class AudioStage(val label: Int) {
    Reading(R.string.import_audio_reading),
    Downloading(R.string.import_audio_downloading),
    Transcribing(R.string.import_audio_transcribing),
    Uploading(R.string.import_audio_uploading),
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
    val desertant = signedIn?.instance?.desertant ?: DesertAntSettings()
    val transcribeOnDevice by container.session.transcribeOnDevice.collectAsStateWithLifecycle()
    val detectLanguage by container.session.detectLanguage.collectAsStateWithLifecycle()

    var source by rememberSaveable { mutableStateOf(Source.Text) }
    var language by rememberSaveable { mutableStateOf(signedIn?.user?.studyLanguage.orEmpty()) }
    var title by rememberSaveable { mutableStateOf("") }
    var text by rememberSaveable { mutableStateOf("") }
    var articleUrl by rememberSaveable { mutableStateOf("") }
    var videoUrl by rememberSaveable { mutableStateOf("") }
    val url = if (source == Source.YouTube) videoUrl else articleUrl
    var busy by rememberSaveable { mutableStateOf(false) }
    var error by rememberSaveable { mutableStateOf<String?>(null) }
    var audioUri by rememberSaveable { mutableStateOf<String?>(null) }
    val audio = remember(audioUri) { audioUri?.let { runCatching { PickedAudio.from(context, Uri.parse(it)) }.getOrNull() } }
    var stage by remember { mutableStateOf<AudioStage?>(null) }
    val pickAudio = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument()) { uri ->
        if (uri != null) {
            audioUri = uri.toString()
            error = null
        }
    }
    val voz = transcribeOnDevice && container.onDevice.canTranscribe(language, desertant)

    // Tongue names the pasted text's language; offer it when it isn't the one picked.
    var detected by remember { mutableStateOf<String?>(null) }
    LaunchedEffect(text, source, detectLanguage, desertant) {
        detected = null
        if (source != Source.Text || !detectLanguage || text.trim().length < 12) return@LaunchedEffect
        delay(400)
        detected = container.onDevice.detectLanguage(text, desertant)?.takeIf { code -> languages.any { it.code == code } }
    }
    val suggestion = detected?.takeIf { it != language }

    val canSubmit = !busy && language.isNotBlank() && when (source) {
        Source.Text -> text.isNotBlank()
        Source.Audio -> audio != null
        else -> url.isNotBlank()
    }

    /** Voz's words for the recording, or null to let the server transcribe it. */
    suspend fun transcribe(picked: PickedAudio): List<com.openlingq.app.data.TimedWord>? {
        if (!voz) return null
        return try {
            stage = AudioStage.Reading
            val samples = AudioDecoder.decode(context, picked.uri)
            container.onDevice.transcribe(
                samples,
                AudioDecoder.SAMPLE_RATE.toDouble(),
                desertant,
                onDownloading = { stage = AudioStage.Downloading },
                onTranscribing = { stage = AudioStage.Transcribing },
            ).takeIf { it.isNotEmpty() }
        } catch (e: CancellationException) {
            throw e
        } catch (e: Throwable) {
            // Unsupported device, no network for the model, a file the phone can't decode, too little memory.
            Log.w("ImportScreen", "On-device transcription failed, the server will transcribe", e)
            null
        }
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
                    Source.Audio -> {
                        val picked = audio!!
                        val words = transcribe(picked)
                        stage = AudioStage.Uploading
                        container.learning.importAudio(picked.body(context), picked.name, title.ifBlank { picked.title }, language, words)
                    }
                }
                onCreated(lesson.id, lesson.status == LessonStatus.Ready)
            } catch (e: Exception) {
                error = e.userMessage(context)
                busy = false
                stage = null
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

                if (source == Source.Text && suggestion != null) {
                    val name = languageName(suggestion, languages.firstOrNull { it.code == suggestion }?.name ?: suggestion, appLocale())
                    Surface(color = MaterialTheme.colorScheme.surfaceContainerHigh, shape = MaterialTheme.shapes.medium) {
                        Row(
                            Modifier.fillMaxWidth().padding(start = 12.dp, end = 4.dp),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                        ) {
                            Icon(Icons.Outlined.AutoAwesome, null, Modifier.size(18.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
                            Text(
                                stringResource(R.string.import_detected_language, name),
                                style = MaterialTheme.typography.bodyMedium,
                                modifier = Modifier.weight(1f),
                            )
                            TextButton(onClick = { language = suggestion }) { Text(stringResource(R.string.import_use_detected_language)) }
                        }
                    }
                }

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
                    Source.Audio -> {
                        OutlinedTextField(
                            colors = fieldColors(),
                            value = title,
                            onValueChange = { title = it },
                            label = { Text(stringResource(R.string.import_title_label)) },
                            placeholder = audio?.let { { Text(it.title) } },
                            singleLine = true,
                            modifier = Modifier.fillMaxWidth(),
                        )
                        OutlinedButton(
                            onClick = { pickAudio.launch(arrayOf("audio/*", "video/mp4", "video/webm")) },
                            enabled = !busy,
                            colors = neutralOutlinedButtonColors(),
                            modifier = Modifier.fillMaxWidth(),
                        ) {
                            Icon(Icons.Outlined.AudioFile, null, Modifier.padding(end = 8.dp).size(18.dp))
                            Text(audio?.name ?: stringResource(R.string.import_audio_pick), maxLines = 1)
                        }
                        Text(
                            when {
                                voz -> stringResource(R.string.import_audio_on_device, OnDeviceModels.VOZ_DOWNLOAD_MB)
                                else -> stringResource(R.string.import_audio_on_server)
                            },
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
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
                stage?.takeIf { busy && source == Source.Audio }?.let {
                    Text(
                        stringResource(it.label),
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.align(Alignment.CenterHorizontally),
                    )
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
