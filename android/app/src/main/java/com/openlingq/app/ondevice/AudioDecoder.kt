package com.openlingq.app.ondevice

import android.content.Context
import android.media.AudioFormat
import android.media.MediaCodec
import android.media.MediaExtractor
import android.media.MediaFormat
import android.net.Uri
import java.io.IOException
import java.nio.ByteOrder
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.sin
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.withContext

/** The recording is too long to hold in memory for an on-device transcription. */
class AudioTooLongException : IOException("The recording is too long to transcribe on this device")

/**
 * Decodes the first audio track of a picked file to mono samples at 16 kHz,
 * the rate Voz works at, with whatever decoders the phone has (MP3, AAC/M4A,
 * Opus, Vorbis, FLAC, WAV, and the audio of MP4 and WebM videos).
 */
object AudioDecoder {
    const val SAMPLE_RATE = 16_000

    suspend fun decode(context: Context, uri: Uri): FloatArray = withContext(Dispatchers.IO) {
        val extractor = MediaExtractor()
        try {
            extractor.setDataSource(context, uri, null)
            val track = (0 until extractor.trackCount).firstOrNull {
                extractor.getTrackFormat(it).getString(MediaFormat.KEY_MIME)?.startsWith("audio/") == true
            } ?: throw IOException("The file has no audio track")
            extractor.selectTrack(track)
            val format = extractor.getTrackFormat(track)
            val durationUs = if (format.containsKey(MediaFormat.KEY_DURATION)) format.getLong(MediaFormat.KEY_DURATION) else -1L
            val expected = if (durationUs > 0) (durationUs / 1_000_000.0 * SAMPLE_RATE).toLong() + SAMPLE_RATE else -1L
            // Leave the app room: the samples may take at most half of what the heap has left.
            val runtime = Runtime.getRuntime()
            val budget = (runtime.maxMemory() - (runtime.totalMemory() - runtime.freeMemory())) / 2 / 4
            if (expected > budget) throw AudioTooLongException()

            val samples = Samples(if (expected > 0) expected.toInt() else SAMPLE_RATE * 60, budget)
            val codec = MediaCodec.createDecoderByType(format.getString(MediaFormat.KEY_MIME)!!)
            try {
                codec.configure(format, null, null, 0)
                codec.start()
                decodeTrack(this, extractor, codec, format, samples)
            } finally {
                try {
                    codec.stop()
                } catch (_: IllegalStateException) {
                    // Never started.
                }
                codec.release()
            }
            samples.toArray()
        } finally {
            extractor.release()
        }
    }

    private fun decodeTrack(
        scope: kotlinx.coroutines.CoroutineScope,
        extractor: MediaExtractor,
        codec: MediaCodec,
        input: MediaFormat,
        samples: Samples,
    ) {
        var channels = input.getInteger(MediaFormat.KEY_CHANNEL_COUNT)
        var rate = input.getInteger(MediaFormat.KEY_SAMPLE_RATE)
        var float = false
        var resampler = Resampler(rate, SAMPLE_RATE, samples)
        val info = MediaCodec.BufferInfo()
        var inputDone = false
        while (true) {
            scope.ensureActive()
            if (!inputDone) {
                val index = codec.dequeueInputBuffer(TIMEOUT_US)
                if (index >= 0) {
                    val buffer = codec.getInputBuffer(index)!!
                    val size = extractor.readSampleData(buffer, 0)
                    if (size < 0) {
                        codec.queueInputBuffer(index, 0, 0, 0, MediaCodec.BUFFER_FLAG_END_OF_STREAM)
                        inputDone = true
                    } else {
                        codec.queueInputBuffer(index, 0, size, extractor.sampleTime, 0)
                        extractor.advance()
                    }
                }
            }
            val index = codec.dequeueOutputBuffer(info, TIMEOUT_US)
            when {
                index == MediaCodec.INFO_OUTPUT_FORMAT_CHANGED -> {
                    val output = codec.outputFormat
                    channels = output.getInteger(MediaFormat.KEY_CHANNEL_COUNT)
                    float = output.containsKey(MediaFormat.KEY_PCM_ENCODING) &&
                        output.getInteger(MediaFormat.KEY_PCM_ENCODING) == AudioFormat.ENCODING_PCM_FLOAT
                    val outputRate = output.getInteger(MediaFormat.KEY_SAMPLE_RATE)
                    if (outputRate != rate) {
                        rate = outputRate
                        resampler = Resampler(rate, SAMPLE_RATE, samples)
                    }
                }
                index >= 0 -> {
                    val buffer = codec.getOutputBuffer(index)
                    if (buffer != null && info.size > 0) {
                        buffer.position(info.offset)
                        buffer.limit(info.offset + info.size)
                        val ordered = buffer.order(ByteOrder.nativeOrder())
                        if (float) {
                            val view = ordered.asFloatBuffer()
                            while (view.remaining() >= channels) {
                                var sum = 0f
                                repeat(channels) { sum += view.get() }
                                resampler.push(sum / channels)
                            }
                        } else {
                            val view = ordered.asShortBuffer()
                            while (view.remaining() >= channels) {
                                var sum = 0f
                                repeat(channels) { sum += view.get() / 32768f }
                                resampler.push(sum / channels)
                            }
                        }
                    }
                    codec.releaseOutputBuffer(index, false)
                    if (info.flags and MediaCodec.BUFFER_FLAG_END_OF_STREAM != 0) return
                }
            }
        }
    }

    private const val TIMEOUT_US = 10_000L
}

/** A growing array of samples that refuses to outgrow [limit]. */
private class Samples(initial: Int, private val limit: Long) {
    private var data = FloatArray(initial.coerceAtLeast(1))
    private var size = 0

    fun add(value: Float) {
        if (size == data.size) {
            val grown = (data.size.toLong() * 3 / 2).coerceAtMost(Int.MAX_VALUE.toLong() - 8)
            if (grown > limit || grown <= size) throw AudioTooLongException()
            data = data.copyOf(grown.toInt())
        }
        data[size++] = value
    }

    fun toArray(): FloatArray = if (size == data.size) data else data.copyOf(size)
}

/**
 * Converts a mono stream to [to] Hz: a low-pass biquad below the new Nyquist
 * when it goes down, then linear interpolation.
 */
private class Resampler(from: Int, private val to: Int, private val out: Samples) {
    private val step = from.toDouble() / to
    private var index = -1L
    private var next = 0.0
    private var previous = 0f

    // RBJ low-pass at 45% of the target rate, Q = 1/sqrt(2).
    private val filter = from > to
    private val b0: Double
    private val b1: Double
    private val b2: Double
    private val a1: Double
    private val a2: Double
    private var x1 = 0.0
    private var x2 = 0.0
    private var y1 = 0.0
    private var y2 = 0.0

    init {
        val w = 2 * PI * (to * 0.45) / from
        val alpha = sin(w) / (2 * 0.7071)
        val a0 = 1 + alpha
        b0 = (1 - cos(w)) / 2 / a0
        b1 = (1 - cos(w)) / a0
        b2 = b0
        a1 = -2 * cos(w) / a0
        a2 = (1 - alpha) / a0
    }

    fun push(sample: Float) {
        val x = if (filter) lowPass(sample.toDouble()).toFloat() else sample
        index++
        if (index == 0L) previous = x
        while (next <= index) {
            val fraction = (next - (index - 1)).toFloat()
            out.add(previous + (x - previous) * fraction)
            next += step
        }
        previous = x
    }

    private fun lowPass(x: Double): Double {
        val y = b0 * x + b1 * x1 + b2 * x2 - a1 * y1 - a2 * y2
        x2 = x1
        x1 = x
        y2 = y1
        y1 = y
        return y
    }
}
