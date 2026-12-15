package com.openlingq.app.ui.home

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import com.openlingq.app.data.HistoryDay
import java.time.LocalDate
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

/** Known words day by day: a line with a soft fill, and the first and last day underneath. */
@Composable
fun HistoryChart(history: List<HistoryDay>, modifier: Modifier = Modifier) {
    val line = MaterialTheme.colorScheme.onSurface
    val grid = MaterialTheme.colorScheme.outlineVariant
    val totals = history.map { it.total.toFloat() }
    val max = (totals.maxOrNull() ?: 0f).coerceAtLeast(1f)
    val min = totals.minOrNull() ?: 0f
    val range = (max - min).coerceAtLeast(1f)
    val format = DateTimeFormatter.ofLocalizedDate(FormatStyle.MEDIUM)
    fun label(day: String?) = day?.let { runCatching { LocalDate.parse(it).format(format) }.getOrNull() }.orEmpty()

    Column(modifier) {
        Canvas(
            Modifier.fillMaxWidth().height(120.dp).semantics {
                contentDescription = history.lastOrNull()?.let { "${it.total}" }.orEmpty()
            },
        ) {
            val inset = 4.dp.toPx()
            val height = size.height - inset * 2
            listOf(0f, 0.5f, 1f).forEach { f ->
                val y = inset + height * f
                drawLine(grid, Offset(0f, y), Offset(size.width, y), strokeWidth = 1.dp.toPx())
            }
            if (totals.size < 2) return@Canvas
            val step = size.width / (totals.size - 1)
            val points = totals.mapIndexed { i, total -> Offset(i * step, inset + height * (1 - (total - min) / range)) }
            val path = Path().apply {
                moveTo(points.first().x, points.first().y)
                points.drop(1).forEach { lineTo(it.x, it.y) }
            }
            val fill = Path().apply {
                addPath(path)
                lineTo(points.last().x, size.height)
                lineTo(points.first().x, size.height)
                close()
            }
            drawPath(fill, Brush.verticalGradient(listOf(line.copy(alpha = 0.18f), line.copy(alpha = 0f))))
            drawPath(path, line, style = Stroke(width = 2.dp.toPx(), cap = StrokeCap.Round, join = StrokeJoin.Round))
            drawCircle(line, radius = 3.5.dp.toPx(), center = points.last())
        }
        Row(Modifier.fillMaxWidth()) {
            Text(
                label(history.firstOrNull()?.day),
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.weight(1f),
            )
            Text(
                label(history.lastOrNull()?.day),
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}
