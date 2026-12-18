package com.openlingq.app.ondevice

import ai.desertant.core.DesertAnt
import ai.desertant.tongue.Reliability
import ai.desertant.tongue.Tongue
import ai.desertant.voz.Voz
import android.content.Context
import android.util.Log
import com.openlingq.app.data.DesertAntSettings
import com.openlingq.app.data.TimedWord
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/**
 * Desert Ant Labs' on-device models (desertant.com): Voz turns a recording into
 * words with their times before it's uploaded, and Tongue names the language of
 * a pasted text. Both run on the phone; nothing leaves it but the license check.
 *
 * The native libraries exist for arm64-v8a and x86_64 only, so every call is
 * ready to find the models missing and fall back to what the server does.
 */
class OnDeviceModels(private val context: Context) {
    private var configuredKey: String? = null
    private var tongue: Tongue? = null
    private var tongueUnavailable = false

    /** Hands the server's API key to the SDK, before the first model loads. */
    @Synchronized
    fun configure(settings: DesertAntSettings) {
        val key = settings.apiKey.trim()
        if (key.isEmpty() || key == configuredKey) return
        DesertAnt.configure(apiKey = key)
        configuredKey = key
    }

    /**
     * The language of [text], when Tongue is confident about it; null when the
     * text is too short or ambiguous, or the model can't run on this device.
     */
    suspend fun detectLanguage(text: String, settings: DesertAntSettings): String? {
        if (!settings.enabled || text.isBlank()) return null
        return withContext(Dispatchers.Default) {
            val model = tongue(settings) ?: return@withContext null
            val detection = runCatching { model.detect(text.trim().take(512)) }.getOrNull() ?: return@withContext null
            detection.language?.takeIf { detection.reliability == Reliability.CONFIDENT && !detection.isTooCloseToCall }
        }
    }

    @Synchronized
    private fun tongue(settings: DesertAntSettings): Tongue? {
        if (tongueUnavailable) return null
        tongue?.let { return it }
        configure(settings)
        return try {
            Tongue.bundled(context).also { tongue = it }
        } catch (e: Throwable) {
            // UnsatisfiedLinkError on a 32-bit device, for one.
            Log.w(TAG, "Tongue can't run here", e)
            tongueUnavailable = true
            null
        }
    }

    /** Whether Voz can transcribe recordings in [language]. */
    fun canTranscribe(language: String, settings: DesertAntSettings): Boolean =
        settings.enabled && language.lowercase() in VOZ_LANGUAGES

    /**
     * Transcribes mono [samples] at [sampleRate] with Voz, downloading the model
     * the first time (about 400 MB). The recognizer is closed afterwards: imports
     * are rare, and the model holds hundreds of megabytes while loaded.
     */
    suspend fun transcribe(
        samples: FloatArray,
        sampleRate: Double,
        settings: DesertAntSettings,
        onDownloading: () -> Unit,
        onTranscribing: () -> Unit,
    ): List<TimedWord> = withContext(Dispatchers.Default) {
        configure(settings)
        Voz(context).use { voz ->
            if (!voz.isDownloaded()) {
                onDownloading()
                voz.download()
            }
            onTranscribing()
            voz.transcribe(samples, sampleRate).words
                .filter { it.text.isNotBlank() }
                .map { TimedWord(it.text, it.start, it.end) }
        }
    }

    private var speech: Voz? = null

    /**
     * What the learner said in [samples] (mono, 16 kHz), for a speaking
     * exercise. Unlike [transcribe], the recognizer stays loaded between
     * sentences until [releaseSpeech], since a lesson asks for several.
     */
    suspend fun transcribeSpeech(samples: FloatArray, settings: DesertAntSettings, onDownloading: () -> Unit): String =
        withContext(Dispatchers.Default) {
            configure(settings)
            val voz = synchronized(this@OnDeviceModels) { speech ?: Voz(context).also { speech = it } }
            if (!voz.isDownloaded()) {
                onDownloading()
                voz.download()
            }
            voz.transcribe(samples, AudioDecoder.SAMPLE_RATE.toDouble()).words
                .map { it.text.trim() }
                .filter { it.isNotEmpty() }
                .joinToString(" ")
        }

    /** Frees the speaking exercises' recognizer and the hundreds of megabytes it holds. */
    fun releaseSpeech() {
        val voz = synchronized(this) { speech.also { speech = null } }
        runCatching { voz?.close() }
    }

    companion object {
        private const val TAG = "OnDeviceModels"

        /** The 25 languages Voz was trained on. */
        val VOZ_LANGUAGES = setOf(
            "bg", "cs", "da", "de", "el", "en", "es", "et", "fi", "fr", "hr", "hu", "it",
            "lt", "lv", "mt", "nl", "pl", "pt", "ro", "ru", "sk", "sl", "sv", "uk",
        )

        /** Voz's first-use download: docs/models/voz.md gives 399 MB for the Ant Kernels files Android runs. */
        const val VOZ_DOWNLOAD_MB = 400
    }
}
