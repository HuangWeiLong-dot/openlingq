package com.openlingq.app.ui.reader

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.gestures.animateScrollBy
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.ArrowBack
import androidx.compose.material.icons.automirrored.outlined.KeyboardArrowLeft
import androidx.compose.material.icons.automirrored.outlined.KeyboardArrowRight
import androidx.compose.material.icons.automirrored.outlined.OpenInNew
import androidx.compose.material.icons.outlined.DoneAll
import androidx.compose.material.icons.outlined.ErrorOutline
import androidx.compose.material.icons.outlined.HourglassTop
import androidx.compose.material.icons.outlined.SmartDisplay
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.openlingq.app.R
import com.openlingq.app.data.LessonStatus
import com.openlingq.app.data.Reader
import com.openlingq.app.data.TermStatus
import com.openlingq.app.playback.AudioState
import com.openlingq.app.reading.LessonText
import com.openlingq.app.reading.WordStatus
import com.openlingq.app.ui.components.EmptyState
import com.openlingq.app.ui.components.ErrorState
import com.openlingq.app.ui.components.Loading
import com.openlingq.app.ui.components.SectionCard
import com.openlingq.app.ui.components.appContainer
import com.openlingq.app.ui.components.openExternally
import com.openlingq.app.ui.components.openInBrowser
import com.openlingq.app.ui.components.rememberSpeaker
import com.openlingq.app.ui.theme.LocalWordColors
import java.text.NumberFormat
import kotlinx.coroutines.launch
import com.openlingq.app.ui.theme.neutralOutlinedButtonColors
import com.openlingq.app.ui.theme.neutralTextButtonColors
import com.openlingq.app.ui.theme.trackColor

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ReaderScreen(id: Long, onBack: () -> Unit, onOpenLesson: (Long) -> Unit) {
    val container = appContainer()
    val model = viewModel(key = "reader-$id") { ReaderViewModel(container, id) }
    val state by model.state.collectAsStateWithLifecycle()
    val entries by model.entries.collectAsStateWithLifecycle()
    val snackbar = remember { SnackbarHostState() }
    val context = LocalContext.current
    val reader = state.reader

    LaunchedEffect(Unit) {
        container.learning.notice?.let {
            container.learning.notice = null
            snackbar.showSnackbar(it)
        }
    }
    LaunchedEffect(Unit) {
        model.events.collect { event ->
            when (event) {
                is ReaderEvent.Message -> snackbar.showSnackbar(event.text)
                is ReaderEvent.Open -> onOpenLesson(event.lessonId)
            }
        }
    }

    val audio = model.audio
    val audioState by (audio?.state ?: remember { kotlinx.coroutines.flow.MutableStateFlow(AudioState()) })
        .collectAsState()

    Scaffold(
        topBar = {
            TopAppBar(
                title = {
                    Column {
                        Text(reader?.lesson?.title.orEmpty(), maxLines = 1, overflow = TextOverflow.Ellipsis)
                        reader?.lesson?.course?.title?.let {
                            Text(
                                it,
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis,
                            )
                        }
                    }
                },
                navigationIcon = {
                    IconButton(onClick = onBack) { Icon(Icons.AutoMirrored.Outlined.ArrowBack, stringResource(R.string.back)) }
                },
                actions = {
                    reader?.lesson?.sourceUrl?.takeIf { reader.lesson.youtubeId == null }?.let { url ->
                        IconButton(onClick = { openInBrowser(context, url) }) {
                            Icon(Icons.AutoMirrored.Outlined.OpenInNew, stringResource(R.string.reader_open_original))
                        }
                    }
                },
            )
        },
        bottomBar = { if (audio != null && reader?.hasAudio == true) AudioBar(audioState, audio) },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        Box(Modifier.padding(padding).fillMaxSize()) {
            val text = state.text
            when {
                reader != null && reader.lesson.status == LessonStatus.Processing -> EmptyState(
                    Icons.Outlined.HourglassTop,
                    stringResource(R.string.reader_processing),
                    stringResource(R.string.reader_processing_hint),
                ) { CircularProgressIndicator() }
                reader != null && reader.lesson.status == LessonStatus.Failed -> EmptyState(
                    Icons.Outlined.ErrorOutline,
                    stringResource(R.string.reader_failed),
                    reader.lesson.error,
                )
                reader != null && text != null -> ReaderContent(reader, text, state, audioState, model)
                state.error != null -> ErrorState(state.error!!, model::load)
                else -> Loading()
            }
        }
    }

    val selected = state.selectedText
    if (selected.isNotEmpty() && reader != null) {
        val sheetState = rememberModalBottomSheetState()
        val speaker = rememberSpeaker()
        val scope = rememberCoroutineScope()
        LaunchedEffect(selected) { model.lookup(selected, reader.lesson.language) }
        val selection = state.selection!!
        WordSheet(
            text = selected,
            language = reader.lesson.language,
            context = state.text?.sentences?.getOrNull(selection.sentence)?.sentence?.text.orEmpty(),
            term = state.terms[selected],
            entry = entries[selected],
            speaker = speaker,
            sheetState = sheetState,
            onStatus = { status, draft ->
                // Choosing a status is the end of looking a word up: back to reading.
                scope.launch { sheetState.hide() }.invokeOnCompletion { model.clearSelection() }
                when (status) {
                    WordStatus.New -> model.forget(selected)
                    WordStatus.Learning -> model.save(selected, TermStatus.Learning, draft)
                    WordStatus.Known -> model.save(selected, TermStatus.Known, draft)
                    WordStatus.Ignored -> model.save(selected, TermStatus.Ignored, draft)
                }
            },
            onSave = { draft -> model.saveDraft(selected, draft) },
            onDismiss = { draft ->
                model.saveDraft(selected, draft)
                model.clearSelection()
            },
            onExtend = if (state.text?.extend(selection) != null) model::extendToNextWord else null,
            phrase = state.text?.phraseOf(selection).orEmpty(),
            onMine = model::mine,
        )
    }
}

@Composable
private fun ReaderContent(reader: Reader, text: LessonText, state: ReaderState, audio: AudioState, model: ReaderViewModel) {
    val list = rememberLazyListState()
    val scope = rememberCoroutineScope()
    val context = LocalContext.current
    val density = LocalDensity.current
    val terms = state.terms
    val phrases = remember(terms, text) { text.phrases(terms) }
    val newWords = remember(terms, text) { text.newWords(terms) }
    val knownShare = remember(terms, text) { text.knownShare(terms) }
    val active = if (reader.hasAudio && audio.ready) text.sentenceAt(audio.positionMs) else null
    val number = NumberFormat.getIntegerInstance()
    val sentenceToBlock = remember(text) {
        buildMap { text.blocks.forEachIndexed { b, block -> block.sentences.forEach { put(it.index, b) } } }
    }

    // Follow the recording: keep the playing sentence on screen.
    LaunchedEffect(active) {
        val block = active?.let { sentenceToBlock[it] } ?: return@LaunchedEffect
        val visible = list.layoutInfo.visibleItemsInfo
        val item = visible.firstOrNull { it.index == block + 1 }
        val viewport = list.layoutInfo.viewportEndOffset
        if (item == null || item.offset < 0 || item.offset + item.size > viewport) list.animateScrollToItem(block + 1, -viewport / 4)
    }

    BoxWithConstraints(Modifier.fillMaxSize()) {
        val viewportPx = with(density) { maxHeight.toPx() }
        val sidePadding = if (maxWidth > 760.dp) (maxWidth - 680.dp) / 2 else 20.dp
        LazyColumn(
            state = list,
            contentPadding = PaddingValues(start = sidePadding, end = sidePadding, top = 8.dp, bottom = 32.dp),
            verticalArrangement = Arrangement.spacedBy(if (text.timed) 4.dp else 20.dp),
            modifier = Modifier.fillMaxSize(),
        ) {
            item(key = "header") { Header(reader, text, newWords.size, knownShare, number) }
            itemsIndexed(text.blocks, key = { index, _ -> "block-$index" }) { index, block ->
                val playFrom = block.sentences.first().sentence.startMs
                LessonBlock(
                    block = block,
                    lesson = text,
                    terms = terms,
                    phrases = phrases,
                    selection = state.selection,
                    active = active != null && block.sentences.any { it.index == active },
                    language = reader.lesson.language,
                    rtl = reader.language.rtl,
                    onSelect = { selection, y ->
                        model.select(selection)
                        // Keep the tapped word above the word sheet.
                        val item = list.layoutInfo.visibleItemsInfo.firstOrNull { it.index == index + 1 }
                        if (item != null) {
                            val wordTop = item.offset + y
                            if (wordTop > viewportPx * 0.3f) scope.launch { list.animateScrollBy(wordTop - viewportPx * 0.15f) }
                        }
                    },
                    onExtend = model::extendTo,
                    onPlay = when {
                        playFrom == null -> null
                        reader.hasAudio -> { { model.audio?.playFrom(playFrom) } }
                        reader.lesson.youtubeId != null -> {
                            { openExternally(context, "https://www.youtube.com/watch?v=${reader.lesson.youtubeId}&t=${playFrom / 1000}s") }
                        }
                        else -> null
                    },
                )
            }
            item(key = "finish") {
                Column(Modifier.padding(top = 16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    FinishCard(state, newWords.size, reader.next != null, number, model::finish)
                    Neighbours(reader, onOpen = model::openNeighbour)
                }
            }
            // Room to scroll the last lines above the word sheet.
            if (state.selection != null) item(key = "sheet-space") { Spacer(Modifier.height(with(density) { (viewportPx * 0.6f).toDp() })) }
        }
    }
}

@Composable
private fun Header(reader: Reader, text: LessonText, newCount: Int, knownShare: Int, number: NumberFormat) {
    val context = LocalContext.current
    val colors = LocalWordColors.current
    Column(Modifier.padding(bottom = 8.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(16.dp)) {
            Text(
                stringResource(R.string.reader_unique_words, number.format(text.uniqueWords.size)),
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                androidx.compose.foundation.Canvas(Modifier.size(10.dp)) { drawRoundRect(colors.new.copy(alpha = 0.5f)) }
                Text(
                    stringResource(R.string.reader_new_words, number.format(newCount)),
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            LinearProgressIndicator(progress = { knownShare / 100f }, modifier = Modifier.weight(1f), trackColor = trackColor())
            Text(
                stringResource(R.string.reader_known_share, knownShare),
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        reader.lesson.youtubeId?.let { video ->
            OutlinedButton(colors = neutralOutlinedButtonColors(), onClick = { openExternally(context, "https://www.youtube.com/watch?v=$video") }) {
                Icon(Icons.Outlined.SmartDisplay, null)
                Text(stringResource(R.string.reader_watch_youtube), Modifier.padding(start = 8.dp))
            }
        }
        if (reader.terms.isEmpty()) {
            Text(
                stringResource(R.string.reader_how_hint),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

@Composable
private fun FinishCard(state: ReaderState, newCount: Int, hasNext: Boolean, number: NumberFormat, onFinish: () -> Unit) {
    SectionCard(
        title = stringResource(if (state.completed) R.string.reader_completed else R.string.reader_finish_title),
        hint = if (newCount > 0) stringResource(R.string.reader_finish_hint, number.format(newCount))
        else stringResource(R.string.reader_finish_no_new),
    ) {
        Button(onClick = onFinish, enabled = !state.finishing) {
            if (state.finishing) {
                CircularProgressIndicator(Modifier.size(18.dp), strokeWidth = 2.dp)
            } else {
                Icon(Icons.Outlined.DoneAll, null)
            }
            Text(
                stringResource(if (hasNext) R.string.reader_finish_and_next else R.string.reader_finish),
                Modifier.padding(start = 8.dp),
            )
        }
    }
}

@Composable
private fun Neighbours(reader: Reader, onOpen: (Long) -> Unit) {
    if (reader.previous == null && reader.next == null) return
    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
        reader.previous?.let { previous ->
            TextButton(colors = neutralTextButtonColors(), onClick = { onOpen(previous.id) }, modifier = Modifier.weight(1f, fill = false)) {
                Icon(Icons.AutoMirrored.Outlined.KeyboardArrowLeft, stringResource(R.string.reader_previous))
                Text(previous.title, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        } ?: Spacer(Modifier)
        reader.next?.let { next ->
            TextButton(colors = neutralTextButtonColors(), onClick = { onOpen(next.id) }, modifier = Modifier.weight(1f, fill = false)) {
                Text(next.title, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Icon(Icons.AutoMirrored.Outlined.KeyboardArrowRight, stringResource(R.string.reader_next))
            }
        }
    }
}
