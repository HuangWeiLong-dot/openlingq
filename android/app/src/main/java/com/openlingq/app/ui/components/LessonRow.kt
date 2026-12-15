package com.openlingq.app.ui.components

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Article
import androidx.compose.material.icons.outlined.CheckCircle
import androidx.compose.material.icons.outlined.ErrorOutline
import androidx.compose.material.icons.outlined.Headphones
import androidx.compose.material.icons.outlined.MenuBook
import androidx.compose.material.icons.outlined.Notes
import androidx.compose.material.icons.outlined.SmartDisplay
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.openlingq.app.R
import com.openlingq.app.data.Lesson
import com.openlingq.app.data.LessonKind
import com.openlingq.app.data.LessonStatus
import com.openlingq.app.ui.theme.trackColor

fun LessonKind.icon(): ImageVector = when (this) {
    LessonKind.Text -> Icons.Outlined.Notes
    LessonKind.Article -> Icons.Outlined.Article
    LessonKind.Book -> Icons.Outlined.MenuBook
    LessonKind.YouTube -> Icons.Outlined.SmartDisplay
    LessonKind.Audio -> Icons.Outlined.Headphones
}

@Composable
fun KindIcon(icon: ImageVector) {
    Surface(shape = MaterialTheme.shapes.small, color = MaterialTheme.colorScheme.surfaceContainerHigh) {
        Box(Modifier.size(40.dp), contentAlignment = Alignment.Center) {
            Icon(icon, null, Modifier.size(20.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}

@Composable
fun LessonRow(
    lesson: Lesson,
    modifier: Modifier = Modifier,
    overline: String? = null,
    horizontalPadding: Dp = 16.dp,
) {
    Row(
        modifier.fillMaxWidth().padding(horizontal = horizontalPadding, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        KindIcon(lesson.kind.icon())
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            overline?.let {
                Text(it, style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            Text(lesson.title, style = MaterialTheme.typography.bodyLarge, maxLines = 2, overflow = TextOverflow.Ellipsis)
            val supporting = MaterialTheme.typography.bodyMedium
            when (lesson.status) {
                LessonStatus.Processing -> Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    Text(stringResource(R.string.lesson_processing), style = supporting, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    LinearProgressIndicator(Modifier.fillMaxWidth(), trackColor = trackColor())
                }
                LessonStatus.Failed -> Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                    Icon(Icons.Outlined.ErrorOutline, null, Modifier.size(16.dp), tint = MaterialTheme.colorScheme.error)
                    Text(
                        lesson.error ?: stringResource(R.string.lesson_failed),
                        style = supporting,
                        color = MaterialTheme.colorScheme.error,
                        maxLines = 2,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
                LessonStatus.Ready -> Text(kindName(lesson.kind), style = supporting, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        if (lesson.completedAt != null) {
            Icon(Icons.Outlined.CheckCircle, stringResource(R.string.lesson_finished), tint = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}
