package com.openlingq.app.ui.reader

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Pause
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material.icons.outlined.Forward5
import androidx.compose.material.icons.outlined.Replay5
import androidx.compose.material3.FilledIconButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Slider
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import com.openlingq.app.R
import com.openlingq.app.playback.AudioState
import com.openlingq.app.playback.LessonAudio
import com.openlingq.app.ui.theme.neutralTextButtonColors
import com.openlingq.app.ui.theme.sliderColors

private fun clock(ms: Long): String {
    val seconds = ms / 1000
    return "%d:%02d".format(seconds / 60, seconds % 60)
}

@Composable
fun AudioBar(state: AudioState, audio: LessonAudio) {
    var scrubbing by remember { mutableStateOf<Float?>(null) }
    Surface(tonalElevation = 3.dp, color = MaterialTheme.colorScheme.surfaceContainer) {
        Column(Modifier.fillMaxWidth().navigationBarsPadding().padding(horizontal = 16.dp, vertical = 4.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(clock(state.positionMs), style = MaterialTheme.typography.labelSmall)
                Slider(
                    value = scrubbing ?: if (state.durationMs > 0) state.positionMs.toFloat() / state.durationMs else 0f,
                    onValueChange = { scrubbing = it },
                    onValueChangeFinished = {
                        scrubbing?.let { audio.seekTo((it * state.durationMs).toLong()) }
                        scrubbing = null
                    },
                    enabled = state.durationMs > 0,
                    colors = sliderColors(),
                    modifier = Modifier.weight(1f),
                )
                Text(clock(state.durationMs), style = MaterialTheme.typography.labelSmall)
            }
            Row(
                Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.Center,
            ) {
                val speedLabel = stringResource(R.string.audio_speed)
                TextButton(colors = neutralTextButtonColors(),
                    onClick = { audio.cycleSpeed() },
                    modifier = Modifier.width(64.dp).semantics { contentDescription = speedLabel },
                ) { Text("${state.speed}×".replace(".0×", "×"), style = MaterialTheme.typography.labelLarge) }
                IconButton(onClick = { audio.skip(-5_000) }) {
                    Icon(Icons.Outlined.Replay5, stringResource(R.string.audio_back))
                }
                FilledIconButton(onClick = { audio.toggle() }, modifier = Modifier.size(52.dp), enabled = state.ready) {
                    Icon(
                        if (state.playing) Icons.Filled.Pause else Icons.Filled.PlayArrow,
                        stringResource(if (state.playing) R.string.audio_pause else R.string.audio_play),
                    )
                }
                IconButton(onClick = { audio.skip(5_000) }) {
                    Icon(Icons.Outlined.Forward5, stringResource(R.string.audio_forward))
                }
                Spacer(Modifier.width(64.dp))
            }
        }
    }
}
