package com.openlingq.app.playback

import android.content.ComponentName
import android.content.Context
import androidx.core.content.ContextCompat
import androidx.media3.common.MediaItem
import androidx.media3.common.MediaMetadata
import androidx.media3.common.Player
import androidx.media3.session.MediaController
import androidx.media3.session.SessionToken
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.suspendCancellableCoroutine

data class AudioState(
    val ready: Boolean = false,
    val playing: Boolean = false,
    val positionMs: Long = 0,
    val durationMs: Long = 0,
    val speed: Float = 1f,
)

/** The reader's handle on PlaybackService for one lesson's recording. */
class LessonAudio(private val context: Context, private val scope: CoroutineScope) {
    private var controller: MediaController? = null
    private var ticker: Job? = null
    private val _state = MutableStateFlow(AudioState())
    val state: StateFlow<AudioState> = _state.asStateFlow()

    private val listener = object : Player.Listener {
        override fun onEvents(player: Player, events: Player.Events) = publish()
    }

    fun load(url: String, lessonId: Long, title: String) {
        scope.launch {
            val token = SessionToken(context, ComponentName(context, PlaybackService::class.java))
            val controller = runCatching { connect(token) }.getOrNull() ?: return@launch
            this@LessonAudio.controller = controller
            controller.addListener(listener)
            val id = "lesson-$lessonId"
            if (controller.currentMediaItem?.mediaId != id) {
                controller.setMediaItem(
                    MediaItem.Builder()
                        .setMediaId(id)
                        .setUri(url)
                        .setMediaMetadata(MediaMetadata.Builder().setTitle(title).setArtist("OpenLingQ").build())
                        .build(),
                )
                controller.prepare()
            }
            publish()
            ticker = scope.launch {
                while (isActive) {
                    if (controller.isPlaying) publish()
                    delay(200)
                }
            }
        }
    }

    fun toggle() = controller?.run { if (isPlaying) pause() else play() }

    fun seekTo(ms: Long) = controller?.run {
        seekTo(ms.coerceAtLeast(0))
        publish()
    }

    fun skip(deltaMs: Long) = controller?.let { seekTo(it.currentPosition + deltaMs) }

    fun playFrom(ms: Long) = controller?.run {
        seekTo(ms)
        play()
    }

    fun cycleSpeed() = controller?.run {
        val speeds = listOf(1f, 1.25f, 1.5f, 0.75f)
        val next = speeds[(speeds.indexOf(playbackParameters.speed).coerceAtLeast(0) + 1) % speeds.size]
        setPlaybackSpeed(next)
        publish()
    }

    fun release() {
        ticker?.cancel()
        controller?.run {
            removeListener(listener)
            release()
        }
        controller = null
    }

    private fun publish() {
        val c = controller ?: return
        _state.value = AudioState(
            ready = c.playbackState == Player.STATE_READY || c.playbackState == Player.STATE_ENDED || c.duration > 0,
            playing = c.isPlaying,
            positionMs = c.currentPosition,
            durationMs = c.duration.coerceAtLeast(0),
            speed = c.playbackParameters.speed,
        )
    }

    private suspend fun connect(token: SessionToken): MediaController = suspendCancellableCoroutine { cont ->
        val future = MediaController.Builder(context, token).buildAsync()
        future.addListener({
            try {
                cont.resume(future.get())
            } catch (e: Exception) {
                cont.resumeWithException(e)
            }
        }, ContextCompat.getMainExecutor(context))
        cont.invokeOnCancellation { future.cancel(true) }
    }
}
