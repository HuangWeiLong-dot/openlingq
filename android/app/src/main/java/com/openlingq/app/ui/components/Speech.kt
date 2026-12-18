package com.openlingq.app.ui.components

import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import com.openlingq.app.speech.Voice
import com.openlingq.app.speech.Voices

/**
 * Reads words aloud with the app's voices: Phonon where the server offers the
 * language and its model is on the device, else the system's TextToSpeech. A
 * language neither can speak (Latin, or one without voice data) gets no listen
 * button: [speaks] is false, and the screen shows the meaning alone.
 */
class Speaker(private val voice: Voice) {
    fun speaks(language: String) = voice.speaks(language)

    fun speak(text: String, language: String) {
        voice.speak(text, language)
    }
}

/** The app's [Speaker]; recomposes when a voice becomes ready, so a listen button can appear. */
@Composable
fun rememberSpeaker(): Speaker {
    val voices: Voices = appContainer().voices
    val changes by voices.changes.collectAsState()
    return remember(changes) { Speaker(voices) }
}
