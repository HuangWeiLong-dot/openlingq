package com.openlingq.app.ondevice

import android.Manifest
import android.media.AudioFormat
import android.media.AudioRecord
import android.media.MediaRecorder
import androidx.annotation.RequiresPermission
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.isActive
import kotlinx.coroutines.withContext

/**
 * Records the microphone as mono samples at 16 kHz, the rate Voz reads, until
 * [stop] is called or [MAX_SECONDS] have passed. Nothing is written to disk.
 */
class Recorder {
    @Volatile private var recording = false

    @RequiresPermission(Manifest.permission.RECORD_AUDIO)
    suspend fun record(): FloatArray = withContext(Dispatchers.IO) {
        val rate = AudioDecoder.SAMPLE_RATE
        val minimum = AudioRecord.getMinBufferSize(rate, AudioFormat.CHANNEL_IN_MONO, AudioFormat.ENCODING_PCM_FLOAT)
        if (minimum <= 0) throw IOException("The microphone can't record at $rate Hz")
        val record = AudioRecord(
            MediaRecorder.AudioSource.VOICE_RECOGNITION,
            rate,
            AudioFormat.CHANNEL_IN_MONO,
            AudioFormat.ENCODING_PCM_FLOAT,
            maxOf(minimum, rate / 10 * 4 * 4),
        )
        if (record.state != AudioRecord.STATE_INITIALIZED) {
            record.release()
            throw IOException("The microphone isn't available")
        }
        val samples = FloatArray(rate * MAX_SECONDS)
        var size = 0
        try {
            recording = true
            record.startRecording()
            val chunk = FloatArray(rate / 10)
            while (recording && isActive && size < samples.size) {
                val read = record.read(chunk, 0, minOf(chunk.size, samples.size - size), AudioRecord.READ_BLOCKING)
                if (read < 0) throw IOException("The microphone stopped ($read)")
                chunk.copyInto(samples, size, 0, read)
                size += read
            }
        } finally {
            recording = false
            runCatching { record.stop() }
            record.release()
        }
        samples.copyOf(size)
    }

    fun stop() {
        recording = false
    }

    companion object {
        const val MAX_SECONDS = 20
    }
}
