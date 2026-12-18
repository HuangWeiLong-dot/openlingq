package com.openlingq.app

import android.speech.tts.TextToSpeech
import com.openlingq.app.speech.SystemVoice
import com.openlingq.app.speech.Voice
import com.openlingq.app.speech.Voices
import com.openlingq.app.ui.components.Speaker
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

private class FakeVoice(private val languages: Set<String>) : Voice {
    val spoken = mutableListOf<Pair<String, String>>()

    override fun speaks(language: String) = language in languages

    override fun speak(text: String, language: String, slowly: Boolean): Boolean {
        if (!speaks(language)) return false
        spoken += text to language
        return true
    }

    override fun stop() = Unit
}

class SpeakerTest {
    // Phonon with the English model the server offers, and a phone whose TextToSpeech has Spanish.
    private val phonon = FakeVoice(setOf("en"))
    private val system = FakeVoice(setOf("es", "en"))
    private val speaker = Speaker(Voices(listOf(phonon, system)))

    @Test
    fun aLanguageNoVoiceKnowsGetsNoListenButtonAndNoSound() {
        assertFalse(speaker.speaks("la"))
        speaker.speak("Salve, amice.", "la")
        assertTrue(phonon.spoken.isEmpty())
        assertTrue(system.spoken.isEmpty())
    }

    @Test
    fun phononFirstThenTheSystemVoice() {
        assertTrue(speaker.speaks("en"))
        assertTrue(speaker.speaks("es"))
        speaker.speak("Hello", "en")
        speaker.speak("Hola", "es")
        assertEquals(listOf("Hello" to "en"), phonon.spoken)
        assertEquals(listOf("Hola" to "es"), system.spoken)
    }

    @Test
    fun onlyAnInstalledLanguageCountsForTextToSpeech() {
        assertTrue(SystemVoice.available(TextToSpeech.LANG_AVAILABLE))
        assertTrue(SystemVoice.available(TextToSpeech.LANG_COUNTRY_AVAILABLE))
        assertTrue(SystemVoice.available(TextToSpeech.LANG_COUNTRY_VAR_AVAILABLE))
        assertFalse(SystemVoice.available(TextToSpeech.LANG_MISSING_DATA))
        assertFalse(SystemVoice.available(TextToSpeech.LANG_NOT_SUPPORTED))
    }
}
