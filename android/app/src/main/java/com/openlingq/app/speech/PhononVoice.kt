package com.openlingq.app.speech

import android.content.Context
import android.media.AudioAttributes
import android.media.AudioFormat
import android.media.AudioTrack
import android.media.PlaybackParams
import android.net.ConnectivityManager
import android.util.Log
import com.openlingq.app.data.PhononLanguage
import java.io.File
import java.io.IOException
import java.util.concurrent.Executors
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import okhttp3.OkHttpClient
import okhttp3.Request

/**
 * Gradium's Phonon (gradium.ai/phonon) speaking on the device, for the
 * languages the server offers (`speech.phonon` of GET /instance). The model
 * files are never part of the app: they are downloaded once from the
 * addresses the server gives, into the app's own storage, and only on an
 * unmetered network. Until a language's files are here, or where the native
 * library isn't in this build, [speaks] is false and the system voice takes
 * over.
 */
class PhononVoice(
    private val context: Context,
    private val http: OkHttpClient,
    private val scope: CoroutineScope,
    private val onChange: () -> Unit,
) : Voice {
    private val root = File(context.filesDir, "phonon")
    private val worker = Executors.newSingleThreadExecutor { Thread(it, "phonon").apply { priority = Thread.NORM_PRIORITY + 1 } }
    private val downloads = Mutex()

    @Volatile private var offer: Map<String, PhononLanguage> = emptyMap()

    @Volatile private var installed: Map<String, File> = emptyMap()

    @Volatile private var stopped = false

    /** The model loaded last; one at a time, as each holds tens of megabytes. */
    private var loaded: Pair<String, PhononTTS>? = null

    /** False once the native library failed to load: this build or this phone can't run Phonon. */
    @Volatile private var runnable = true

    /** Takes the server's offer, then fetches what is missing when the network allows it. */
    fun offer(languages: List<PhononLanguage>) {
        offer = languages.associateBy { it.language }
        if (!runnable || !libraryPresent()) return
        installed = languages.mapNotNull { language -> folder(language).takeIf { complete(it) }?.let { language.language to it } }.toMap()
        onChange()
        scope.launch(Dispatchers.IO) { downloadMissing() }
    }

    override fun speaks(language: String) = runnable && installed.containsKey(language)

    override fun speak(text: String, language: String, slowly: Boolean): Boolean {
        val folder = installed[language] ?: return false
        val voice = offer[language]?.voice?.name ?: return false
        stopped = false
        worker.execute {
            try {
                play(text, language, folder, voice, slowly)
            } catch (e: Throwable) {
                // UnsatisfiedLinkError without the library, or a model that won't load.
                Log.w(TAG, "Phonon can't speak $language", e)
                if (e is LinkageError) runnable = false
                installed = installed - language
                onChange()
            }
        }
        return true
    }

    override fun stop() {
        stopped = true
    }

    private fun play(text: String, language: String, folder: File, voice: String, slowly: Boolean) {
        val tts = loaded?.takeIf { it.first == language }?.second ?: run {
            loaded?.second?.close()
            loaded = null
            // Phones mix fast and slow cores: two threads, as Gradium advises, set before the first model.
            android.system.Os.setenv("RAYON_NUM_THREADS", "2", false)
            PhononTTS(folder.path, language).also { model ->
                model.voices.firstOrNull { it == voice }?.let(model::setVoice) ?: model.voices.firstOrNull()?.let(model::setVoice)
                loaded = language to model
            }
        }
        val rate = offer[language]?.sampleRate ?: 24_000
        val track = AudioTrack.Builder()
            .setAudioAttributes(
                AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_MEDIA).setContentType(AudioAttributes.CONTENT_TYPE_SPEECH).build(),
            )
            .setAudioFormat(
                AudioFormat.Builder()
                    .setEncoding(AudioFormat.ENCODING_PCM_FLOAT)
                    .setSampleRate(rate)
                    .setChannelMask(AudioFormat.CHANNEL_OUT_MONO)
                    .build(),
            )
            .setTransferMode(AudioTrack.MODE_STREAM)
            .build()
        try {
            // Slower without a lower pitch: the track stretches time.
            if (slowly) runCatching { track.playbackParams = PlaybackParams().setSpeed(0.7f).setPitch(1f) }
            track.play()
            tts.speak(text) { pcm ->
                if (!stopped) track.write(pcm, 0, pcm.size, AudioTrack.WRITE_BLOCKING)
                !stopped
            }
            if (!stopped) {
                // Let the last frames play out before the track is freed.
                val frames = track.playbackHeadPosition
                track.stop()
                var waited = 0
                while (!stopped && track.playbackHeadPosition < frames && waited < 3_000) {
                    Thread.sleep(20)
                    waited += 20
                }
            }
        } finally {
            runCatching { track.stop() }
            track.release()
        }
    }

    private suspend fun downloadMissing() = downloads.withLock {
        val manager = context.getSystemService(ConnectivityManager::class.java)
        for (language in offer.values) {
            if (installed.containsKey(language.language)) continue
            // A model is tens of megabytes: never over mobile data.
            if (manager?.isActiveNetworkMetered != false) return@withLock
            try {
                val folder = folder(language)
                fetch(language, folder)
                installed = installed + (language.language to folder)
                onChange()
            } catch (e: IOException) {
                Log.w(TAG, "Couldn't download the Phonon model for ${language.language}", e)
            }
        }
        // Older revisions of a language's model are of no more use.
        root.listFiles()?.filter { dir -> offer.values.none { folder(it) == dir } }?.forEach { it.deleteRecursively() }
    }

    private fun fetch(language: PhononLanguage, folder: File) {
        val partial = File(folder.path + ".partial").apply { deleteRecursively(); mkdirs() }
        val files = listOf(
            "config.json" to language.files.config,
            "tokenizer.json" to language.files.tokenizer,
            "model.q8.gguf" to language.files.weightsQ8,
            "voices/${language.voice.name}.safetensors" to language.voice.url,
        )
        for ((name, url) in files) {
            if (url.isBlank()) throw IOException("No address for $name")
            val target = File(partial, name).apply { parentFile?.mkdirs() }
            http.newCall(Request.Builder().url(url).header("Accept", "*/*").build()).execute().use { response ->
                if (!response.isSuccessful) throw IOException("${response.code} for $name")
                target.outputStream().use { out -> response.body.byteStream().copyTo(out) }
            }
        }
        folder.deleteRecursively()
        if (!partial.renameTo(folder)) throw IOException("Couldn't install the model")
        File(folder, DONE).writeText(language.revision)
    }

    private fun folder(language: PhononLanguage) = File(root, "${language.language}-${language.revision.take(12)}")

    private fun complete(folder: File) = File(folder, DONE).exists()

    /** Whether this build carries libptts_ffi.so (see scripts/phonon.sh); JNA would fail without it. */
    private fun libraryPresent(): Boolean {
        val present = try {
            System.loadLibrary("ptts_ffi")
            true
        } catch (_: UnsatisfiedLinkError) {
            false
        }
        if (!present) runnable = false
        return present
    }

    companion object {
        private const val TAG = "PhononVoice"
        private const val DONE = ".installed"
    }
}
