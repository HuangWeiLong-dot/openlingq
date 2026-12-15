package com.openlingq.app.ui.components

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import androidx.browser.customtabs.CustomTabsIntent
import androidx.core.net.toUri
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.CloudOff
import androidx.compose.material.icons.outlined.CloudSync
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.openlingq.app.AppContainer
import com.openlingq.app.OpenLingQApp
import com.openlingq.app.R
import com.openlingq.app.data.ApiJson
import com.openlingq.app.data.LessonKind
import com.openlingq.app.data.TermStatus
import com.openlingq.app.data.ValidationError
import com.openlingq.app.reading.WordStatus
import java.io.IOException
import retrofit2.HttpException
import com.openlingq.app.ui.theme.neutralOutlinedButtonColors

@Composable
fun appContainer(): AppContainer = (LocalContext.current.applicationContext as OpenLingQApp).container

/** What to tell the user about a failed request: the server's own message when it gave one. */
fun Throwable.userMessage(context: Context): String = when (this) {
    is HttpException -> response()?.errorBody()?.string()
        ?.let { runCatching { ApiJson.decodeFromString(ValidationError.serializer(), it) }.getOrNull() }
        ?.let { it.errors.values.flatten().firstOrNull() ?: it.message }
        ?: context.getString(R.string.error_generic)
    is IOException -> context.getString(R.string.error_unreachable)
    else -> context.getString(R.string.error_generic)
}

fun openInBrowser(context: Context, url: String) {
    try {
        CustomTabsIntent.Builder().setShowTitle(true).build().launchUrl(context, url.toUri())
    } catch (_: ActivityNotFoundException) {
        context.startActivity(Intent(Intent.ACTION_VIEW, url.toUri()))
    }
}

/** Opens a link in the app that handles it, such as YouTube, falling back to the browser. */
fun openExternally(context: Context, url: String) {
    try {
        context.startActivity(Intent(Intent.ACTION_VIEW, url.toUri()).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
    } catch (_: ActivityNotFoundException) {
        openInBrowser(context, url)
    }
}

@Composable
fun statusName(status: WordStatus): String = stringResource(
    when (status) {
        WordStatus.New -> R.string.status_new
        WordStatus.Learning -> R.string.status_learning
        WordStatus.Known -> R.string.status_known
        WordStatus.Ignored -> R.string.status_ignored
    },
)

@Composable
fun statusName(status: TermStatus): String = stringResource(
    when (status) {
        TermStatus.Learning -> R.string.status_learning
        TermStatus.Known -> R.string.status_known
        TermStatus.Ignored -> R.string.status_ignored
    },
)

@Composable
fun kindName(kind: LessonKind): String = stringResource(
    when (kind) {
        LessonKind.Text -> R.string.kind_text
        LessonKind.Article -> R.string.kind_article
        LessonKind.Book -> R.string.kind_book
        LessonKind.YouTube -> R.string.kind_youtube
        LessonKind.Audio -> R.string.kind_audio
    },
)

@Composable
fun Loading(modifier: Modifier = Modifier) {
    Box(modifier.fillMaxSize(), contentAlignment = Alignment.Center) { CircularProgressIndicator() }
}

@Composable
fun EmptyState(
    icon: ImageVector,
    title: String,
    hint: String?,
    modifier: Modifier = Modifier,
    action: (@Composable () -> Unit)? = null,
) {
    Box(modifier.fillMaxSize().padding(32.dp), contentAlignment = Alignment.Center) {
        Column(
            Modifier.widthIn(max = 420.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Surface(shape = MaterialTheme.shapes.medium, color = MaterialTheme.colorScheme.surfaceContainerHigh) {
                Icon(icon, null, Modifier.padding(12.dp).size(28.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            Spacer(Modifier.height(4.dp))
            Text(title, style = MaterialTheme.typography.titleMedium, textAlign = TextAlign.Center)
            if (hint != null) {
                Text(
                    hint,
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    textAlign = TextAlign.Center,
                )
            }
            if (action != null) {
                Spacer(Modifier.height(8.dp))
                action()
            }
        }
    }
}

@Composable
fun ErrorState(message: String, onRetry: () -> Unit, modifier: Modifier = Modifier) {
    EmptyState(Icons.Outlined.CloudOff, message, null, modifier) {
        OutlinedButton(colors = neutralOutlinedButtonColors(), onClick = onRetry) { Text(stringResource(R.string.retry)) }
    }
}

/** A thin strip saying the app is offline, or that changes are waiting to be sent. */
@Composable
fun OfflineBanner(modifier: Modifier = Modifier) {
    val container = appContainer()
    val online by container.connectivity.online.collectAsStateWithLifecycle()
    val reachable by container.reachable.collectAsStateWithLifecycle()
    val pending by container.outbox.pending.collectAsStateWithLifecycle(initialValue = 0)
    val offline = !online || !reachable
    AnimatedVisibility(visible = offline || pending > 0, modifier = modifier) {
        Surface(color = MaterialTheme.colorScheme.surfaceContainerHighest) {
            Row(
                Modifier.fillMaxWidth().navigationBarsPadding().padding(horizontal = 16.dp, vertical = 6.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                Icon(
                    if (offline) Icons.Outlined.CloudOff else Icons.Outlined.CloudSync,
                    null,
                    Modifier.size(16.dp),
                    tint = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Text(
                    if (offline) stringResource(R.string.offline_banner)
                    else pluralStringResource(R.plurals.pending_changes, pending, pending),
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}
