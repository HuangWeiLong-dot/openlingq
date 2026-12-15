package com.openlingq.app

import com.openlingq.app.reading.Tokenizer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

// android.icu only exists on Android: Robolectric provides it on the JVM.
@RunWith(RobolectricTestRunner::class)
class TokenizerTest {
    private fun words(text: String, language: String) =
        Tokenizer(language).tokenize(text).filter { it.isWord }.map { it.key }

    @Test
    fun splitsSpanishIntoWordsAndKeepsEverythingElse() {
        val text = "¡Hola, zorro! ¿Qué tal?"
        val tokens = Tokenizer("es").tokenize(text)
        assertEquals(text, tokens.joinToString("") { it.text })
        assertEquals(listOf("hola", "zorro", "qué", "tal"), tokens.filter { it.isWord }.map { it.key })
        assertTrue(tokens.filterNot { it.isWord }.all { it.key.isEmpty() })
    }

    @Test
    fun keepsFrenchElisionsTogetherAndSkipsSpacedPunctuation() {
        assertEquals(listOf("l’homme", "est", "là"), words("L’homme est là !", "fr"))
        assertEquals(listOf("aujourd'hui", "c'est", "fini"), words("« Aujourd'hui, c'est fini. »", "fr"))
    }

    @Test
    fun countsNumbersAsWords() {
        assertEquals(listOf("en", "1969"), words("En 1969.", "es"))
    }

    @Test
    fun splitsJapaneseWithoutSpacesWithTheDictionary() {
        val tokens = Tokenizer("ja").tokenize("私は猫が好きです。")
        val words = tokens.filter { it.isWord }.map { it.text }
        assertTrue("expected several words, got $words", words.size >= 4)
        assertTrue(words.contains("猫"))
        assertFalse(words.any { it.contains("。") })
        assertEquals("私は猫が好きです。", tokens.joinToString("") { it.text })
    }
}
