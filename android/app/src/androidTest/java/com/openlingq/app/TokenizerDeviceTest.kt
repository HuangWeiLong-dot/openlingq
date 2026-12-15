package com.openlingq.app

import androidx.test.ext.junit.runners.AndroidJUnit4
import com.openlingq.app.reading.Tokenizer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/** The device's own ICU, which is what the reader really uses. */
@RunWith(AndroidJUnit4::class)
class TokenizerDeviceTest {
    @Test
    fun japaneseSplitsIntoWords() {
        val words = Tokenizer("ja").tokenize("私は猫が好きです。").filter { it.isWord }.map { it.text }
        assertTrue(words.toString(), words.size >= 4 && "猫" in words)
    }

    @Test
    fun frenchKeepsElisions() {
        val words = Tokenizer("fr").tokenize("L’homme dit : « C'est là. »").filter { it.isWord }.map { it.key }
        assertEquals(listOf("l’homme", "dit", "c'est", "là"), words)
    }
}
