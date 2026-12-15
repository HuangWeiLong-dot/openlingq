package com.openlingq.app.ui.reader

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLayoutResult
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.intl.LocaleList
import androidx.compose.ui.text.style.TextDirection
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.openlingq.app.R
import com.openlingq.app.data.TermStatus
import com.openlingq.app.data.TermView
import com.openlingq.app.reading.Block
import com.openlingq.app.reading.LessonText
import com.openlingq.app.reading.Selection
import com.openlingq.app.reading.WordStatus
import com.openlingq.app.reading.statusOf
import com.openlingq.app.ui.theme.LocalWordColors

/** Where a word token sits in a block's text. */
private data class WordSpan(val sentence: Int, val token: Int, val start: Int, val end: Int, val key: String)

private class BlockLayout(val text: String, val words: List<WordSpan>)

private fun layoutOf(block: Block, joiner: String, timed: Boolean): BlockLayout {
    val text = StringBuilder()
    val words = mutableListOf<WordSpan>()
    block.sentences.forEach { sentence ->
        sentence.tokens.forEachIndexed { index, token ->
            if (token.isWord) words += WordSpan(sentence.index, index, text.length, text.length + token.text.length, token.key)
            text.append(token.text)
        }
        if (!timed) text.append(joiner)
    }
    return BlockLayout(text.toString().trimEnd(), words)
}

fun readerTextStyle(base: TextStyle, language: String, rtl: Boolean) = base.copy(
    fontSize = 20.sp,
    lineHeight = 36.sp,
    localeList = LocaleList(language),
    textDirection = if (rtl) TextDirection.Rtl else TextDirection.Content,
)

/**
 * A paragraph (or, in timed lessons, a sentence) with each word coloured by
 * how well it's known: new words blue, learning words yellow, saved phrases
 * underlined. Tapping a word selects it; long-pressing one grows the
 * selection to it, to save a phrase.
 */
@Composable
fun LessonBlock(
    block: Block,
    lesson: LessonText,
    terms: Map<String, TermView>,
    phrases: List<TermView>,
    selection: Selection?,
    active: Boolean,
    language: String,
    rtl: Boolean,
    onSelect: (Selection, yInBlock: Float) -> Unit,
    onExtend: (Selection) -> Unit,
    onPlay: (() -> Unit)?,
    modifier: Modifier = Modifier,
) {
    val layout = remember(block, lesson.timed) { layoutOf(block, lesson.joiner, lesson.timed) }
    val colors = LocalWordColors.current
    // Like the web, the selected word is inverted rather than yellow, so it stands apart from the status colours.
    val selectedBackground = MaterialTheme.colorScheme.onSurface
    val selectedText = MaterialTheme.colorScheme.surface
    val style = readerTextStyle(MaterialTheme.typography.bodyLarge, language, rtl)
    val density = LocalDensity.current
    val fontPx = with(density) { style.fontSize.toPx() }
    val radius = with(density) { 5.dp.toPx() }
    val underline = with(density) { 2.dp.toPx() }
    var result by remember { mutableStateOf<TextLayoutResult?>(null) }

    val selectedRange = selection?.let { s ->
        layout.words.filter { it.sentence == s.sentence && it.token in s.start..s.end }
            .takeIf { it.isNotEmpty() }
            ?.let { it.first().start until it.last().end }
    }
    val annotated = remember(layout, selectedRange, selectedText) {
        buildAnnotatedString {
            if (selectedRange == null) {
                append(layout.text)
            } else {
                append(layout.text.substring(0, selectedRange.first))
                withStyle(SpanStyle(color = selectedText)) { append(layout.text.substring(selectedRange.first, selectedRange.last + 1)) }
                append(layout.text.substring(selectedRange.last + 1))
            }
        }
    }

    val phraseOf = remember(block, phrases) {
        block.sentences.associate { it.index to lesson.phraseMatches(it, phrases) }
    }

    fun boxes(text: TextLayoutResult, start: Int, end: Int): List<Rect> {
        val rects = mutableListOf<Rect>()
        var line = -1
        var current: Rect? = null
        for (i in start until minOf(end, text.layoutInput.text.length)) {
            val box = text.getBoundingBox(i)
            val l = text.getLineForOffset(i)
            current = if (l != line || current == null) {
                current?.let(rects::add)
                line = l
                box
            } else {
                Rect(minOf(current.left, box.left), current.top, maxOf(current.right, box.right), current.bottom)
            }
        }
        current?.let(rects::add)
        // Line boxes span the full, generous line height: hug the glyphs instead.
        return rects.map { r ->
            val baseline = text.getLineBaseline(text.getLineForVerticalPosition(r.center.y))
            Rect(r.left - 1.5f, baseline - fontPx * 0.98f, r.right + 1.5f, baseline + fontPx * 0.32f)
        }
    }

    val highlights = remember(result, terms, selectedRange, phraseOf, colors, selectedBackground) {
        val text = result ?: return@remember emptyList<Pair<Rect, Color>>()
        buildList {
            layout.words.forEach { word ->
                val selected = selectedRange != null && word.start >= selectedRange.first && word.end <= selectedRange.last + 1
                val color = when {
                    selected -> selectedBackground
                    else -> when (terms.statusOf(word.key)) {
                        WordStatus.New -> colors.new
                        WordStatus.Learning -> colors.learning
                        else -> null
                    }
                }
                if (color != null) boxes(text, word.start, word.end).forEach { add(it to color) }
                val phrase = phraseOf[word.sentence]?.get(word.token)
                if (phrase != null && !selected) {
                    val line = if (phrase.status == TermStatus.Known) colors.phraseKnown else colors.phraseLearning
                    boxes(text, word.start, word.end).forEach { r ->
                        add(Rect(r.left, r.bottom + underline, r.right, r.bottom + underline * 2) to line)
                    }
                }
            }
        }
    }

    fun wordAt(position: Offset): Pair<WordSpan, Float>? {
        val text = result ?: return null
        val offset = text.getOffsetForPosition(position)
        val slop = with(density) { 6.dp.toPx() }
        return layout.words
            .filter { offset in it.start..it.end }
            .firstNotNullOfOrNull { word ->
                boxes(text, word.start, word.end)
                    .firstOrNull { r -> r.inflate(slop).contains(position) }
                    ?.let { word to it.top }
            }
    }

    val textModifier = Modifier
        .fillMaxWidth()
        .drawBehind {
            highlights.forEach { (rect, color) ->
                drawRoundRect(color, Offset(rect.left, rect.top), Size(rect.width, rect.height), CornerRadius(radius))
            }
        }
        .pointerInput(layout, result) {
            detectTapGestures(
                onTap = { position ->
                    wordAt(position)?.let { (word, y) -> onSelect(Selection(word.sentence, word.token, word.token), y) }
                },
                onLongPress = { position ->
                    wordAt(position)?.let { (word, _) -> onExtend(Selection(word.sentence, word.token, word.token)) }
                },
            )
        }

    if (lesson.timed) {
        Row(
            modifier
                .fillMaxWidth()
                .background(if (active) colors.activeSentence else Color.Transparent, MaterialTheme.shapes.small)
                .then(
                    if (active) Modifier.border(1.dp, MaterialTheme.colorScheme.onSurface.copy(alpha = 0.15f), MaterialTheme.shapes.small)
                    else Modifier,
                )
                .padding(vertical = 2.dp),
            verticalAlignment = Alignment.Top,
        ) {
            if (onPlay != null) {
                IconButton(onClick = onPlay, modifier = Modifier.size(36.dp).padding(top = 2.dp)) {
                    Icon(
                        Icons.Filled.PlayArrow,
                        stringResource(R.string.reader_play_sentence),
                        Modifier.size(18.dp),
                        tint = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
            Text(
                annotated,
                style = style,
                onTextLayout = { result = it },
                modifier = textModifier.weight(1f).padding(end = 8.dp, start = if (onPlay == null) 8.dp else 0.dp).testTag("block"),
            )
        }
    } else {
        Text(annotated, style = style, onTextLayout = { result = it }, modifier = modifier.then(textModifier).testTag("block"))
    }
}
