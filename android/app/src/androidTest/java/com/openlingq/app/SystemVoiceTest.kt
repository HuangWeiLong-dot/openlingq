package com.openlingq.app

import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import com.openlingq.app.speech.SystemVoice
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import org.junit.Assert.assertFalse
import org.junit.Assume.assumeTrue
import org.junit.Test
import org.junit.runner.RunWith

/** The phone's TextToSpeech never reads Latin with another language's voice. */
@RunWith(AndroidJUnit4::class)
class SystemVoiceTest {
    @Test
    fun latinHasNoSystemVoice() {
        val ready = CountDownLatch(1)
        val voice = SystemVoice(InstrumentationRegistry.getInstrumentation().targetContext) { ready.countDown() }
        assumeTrue("No TextToSpeech engine", ready.await(20, TimeUnit.SECONDS) && voice.speaks("en"))
        assertFalse(voice.speaks("la"))
        assertFalse(voice.speak("Salve, amice.", "la"))
    }
}
