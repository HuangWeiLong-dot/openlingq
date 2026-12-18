package com.openlingq.app

import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import com.openlingq.app.data.ApiJson
import com.openlingq.app.data.Instance
import com.openlingq.app.speech.PhononTTS
import java.io.File
import okhttp3.OkHttpClient
import okhttp3.Request
import org.junit.Assert.assertTrue
import org.junit.Assume.assumeTrue
import org.junit.Test
import org.junit.runner.RunWith

/**
 * Speaks with Phonon on the device, from the model files a server offers.
 * Opt-in, as it downloads a model (about 35 MB) and needs the native library
 * (scripts/phonon.sh): `-Pandroid.testInstrumentationRunnerArguments.phonon=http://10.0.2.2:8000`.
 */
@RunWith(AndroidJUnit4::class)
class PhononTest {
    @Test
    fun speaksEnglishFromTheServersOffer() {
        val server = InstrumentationRegistry.getArguments().getString("phonon")
        assumeTrue("No server given", server != null)
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        val http = OkHttpClient()
        val body = http.newCall(Request.Builder().url("$server/api/v1/instance").header("Accept", "application/json").build())
            .execute().use { it.body.string() }
        val english = ApiJson.decodeFromString(Instance.serializer(), body).speech.phonon.firstOrNull { it.language == "en" }
        assumeTrue("The server offers no English model", english != null)

        val folder = File(context.cacheDir, "phonon-test").apply { mkdirs() }
        val files = mapOf(
            "config.json" to english!!.files.config,
            "tokenizer.json" to english.files.tokenizer,
            "model.q8.gguf" to english.files.weightsQ8,
            "voices/${english.voice.name}.safetensors" to english.voice.url,
        )
        files.forEach { (name, url) ->
            val target = File(folder, name).apply { parentFile?.mkdirs() }
            if (target.length() > 0) return@forEach
            http.newCall(Request.Builder().url(url).build()).execute().use { response ->
                assertTrue("$name: ${response.code}", response.isSuccessful)
                target.outputStream().use { response.body.byteStream().copyTo(it) }
            }
        }

        var samples = 0
        PhononTTS(folder.path, "en").use { tts ->
            assertTrue(english.voice.name in tts.voices)
            tts.setVoice(english.voice.name)
            val result = tts.speak("Hello, my name is Ana.") { pcm ->
                samples += pcm.size
                true
            }
            assertTrue(result.samples > 0)
        }
        // Over half a second of 24 kHz audio for a short sentence.
        assertTrue("$samples samples", samples > 12_000)
    }
}
