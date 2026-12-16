package com.openlingq.app

import androidx.test.core.app.ApplicationProvider
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.openlingq.app.data.DesertAntSettings
import com.openlingq.app.ondevice.OnDeviceModels
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/** Tongue's native library loads on the device and names a text's language. Voz is left out: it downloads 400 MB. */
@RunWith(AndroidJUnit4::class)
class OnDeviceModelsTest {
    private val models = OnDeviceModels(ApplicationProvider.getApplicationContext())

    @Test
    fun detectsTheLanguageOfAText() = runTest {
        val settings = DesertAntSettings()
        assertEquals("de", models.detectLanguage("Kann ich das bitte haben? Ich möchte es heute kaufen.", settings))
        assertEquals("es", models.detectLanguage("Mañana vamos a la playa con mis amigos del colegio.", settings))
    }

    @Test
    fun staysQuietWhenTheServerTurnsTheModelsOff() = runTest {
        assertNull(models.detectLanguage("Kann ich das bitte haben?", DesertAntSettings(enabled = false)))
    }

    @Test
    fun knowsWhichLanguagesVozTranscribes() {
        assertTrue(models.canTranscribe("fr", DesertAntSettings()))
        assertTrue(!models.canTranscribe("ja", DesertAntSettings()))
    }
}
