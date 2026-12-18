package com.openlingq.app.speech

import android.content.Context
import android.speech.tts.TextToSpeech
import java.util.Locale
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update

/** Something that reads sentences aloud in some languages. */
interface Voice {
    /** Whether [language] can be spoken now. */
    fun speaks(language: String): Boolean

    /** Reads [text] aloud, slower with [slowly]; false when it can't. */
    fun speak(text: String, language: String, slowly: Boolean = false): Boolean

    fun stop()
}

/**
 * The voices the guided courses listen with: Phonon on the device where its
 * model for the language is installed, else the system's TextToSpeech. Where
 * neither speaks the language, the player shows the meaning instead.
 */
class Voices(private val voices: List<Voice>) : Voice {
    private val _changes = MutableStateFlow(0)

    /** Bumped whenever a voice becomes ready or goes away, for the screen to look again. */
    val changes: StateFlow<Int> = _changes.asStateFlow()

    fun changed() = _changes.update { it + 1 }

    override fun speaks(language: String) = voices.any { it.speaks(language) }

    override fun speak(text: String, language: String, slowly: Boolean): Boolean {
        voices.forEach { it.stop() }
        return voices.firstOrNull { it.speaks(language) }?.speak(text, language, slowly) == true
    }

    override fun stop() = voices.forEach { it.stop() }
}

/** Android's TextToSpeech, with whatever engine and voice data the phone has. */
class SystemVoice(context: Context, private val onReady: () -> Unit) : Voice {
    @Volatile private var ready = false
    private val known = mutableMapOf<String, Boolean>()
    private val tts = TextToSpeech(context.applicationContext) { status ->
        ready = status == TextToSpeech.SUCCESS
        onReady()
    }

    override fun speaks(language: String): Boolean {
        if (!ready) return false
        return synchronized(known) {
            known.getOrPut(language) {
                runCatching { available(tts.isLanguageAvailable(Locale.forLanguageTag(language))) }
                    .getOrDefault(false)
            }
        }
    }

    override fun speak(text: String, language: String, slowly: Boolean): Boolean {
        if (!speaks(language)) return false
        // Never read a language with another one's voice: setLanguage falls back silently otherwise.
        if (tts.setLanguage(Locale.forLanguageTag(language)) < TextToSpeech.LANG_AVAILABLE) return false
        tts.setSpeechRate(if (slowly) 0.6f else 1f)
        return tts.speak(text, TextToSpeech.QUEUE_FLUSH, null, text) == TextToSpeech.SUCCESS
    }

    override fun stop() {
        if (ready) tts.stop()
    }

    companion object {
        /** An answer of isLanguageAvailable that means a voice of that language is installed. */
        fun available(result: Int) = result >= TextToSpeech.LANG_AVAILABLE
    }
}
