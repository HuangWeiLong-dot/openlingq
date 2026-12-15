package com.openlingq.app.ui.components

import android.speech.tts.TextToSpeech
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.platform.LocalContext
import java.util.Locale

/** Reads words aloud with the device's text-to-speech engine; null until it's ready. */
class Speaker(private val tts: TextToSpeech) {
    fun speak(text: String, language: String) {
        tts.language = Locale.forLanguageTag(language)
        tts.speak(text, TextToSpeech.QUEUE_FLUSH, null, text)
    }
}

@Composable
fun rememberSpeaker(): Speaker? {
    val context = LocalContext.current
    var ready by remember { mutableStateOf(false) }
    val tts = remember { TextToSpeech(context.applicationContext) { status -> ready = status == TextToSpeech.SUCCESS } }
    DisposableEffect(tts) { onDispose { tts.shutdown() } }
    return remember(ready) { if (ready) Speaker(tts) else null }
}
