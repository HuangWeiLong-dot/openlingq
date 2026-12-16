package com.openlingq.app

import android.content.Context
import android.net.Uri
import androidx.test.core.app.ApplicationProvider
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.openlingq.app.ondevice.AudioDecoder
import java.io.File
import java.nio.ByteBuffer
import java.nio.ByteOrder
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.sin
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/** Recordings come out as mono samples at 16 kHz, whatever their rate and channels, as Voz wants them. */
@RunWith(AndroidJUnit4::class)
class AudioDecoderTest {
    private val context: Context = ApplicationProvider.getApplicationContext()

    @Test
    fun decodesStereo44kTo16kMono() = runTest {
        val file = wav(rate = 44_100, channels = 2, seconds = 2.0)
        val samples = AudioDecoder.decode(context, Uri.fromFile(file))
        assertTrue("got ${samples.size} samples", abs(samples.size - 32_000) < 200)
        // A 440 Hz tone at half scale survives the low-pass.
        val peak = samples.drop(1_000).take(10_000).maxOf { abs(it) }
        assertTrue("peak $peak", peak in 0.4f..0.6f)
    }

    private fun wav(rate: Int, channels: Int, seconds: Double): File {
        val frames = (rate * seconds).toInt()
        val data = ByteBuffer.allocate(frames * channels * 2).order(ByteOrder.LITTLE_ENDIAN)
        repeat(frames) { i ->
            val value = (sin(2 * PI * 440 * i / rate) * 0.5 * Short.MAX_VALUE).toInt().toShort()
            repeat(channels) { data.putShort(value) }
        }
        val header = ByteBuffer.allocate(44).order(ByteOrder.LITTLE_ENDIAN).apply {
            put("RIFF".toByteArray()); putInt(36 + data.capacity()); put("WAVE".toByteArray())
            put("fmt ".toByteArray()); putInt(16); putShort(1); putShort(channels.toShort())
            putInt(rate); putInt(rate * channels * 2); putShort((channels * 2).toShort()); putShort(16)
            put("data".toByteArray()); putInt(data.capacity())
        }
        return File(context.cacheDir, "tone.wav").apply { writeBytes(header.array() + data.array()) }
    }
}
