package com.openlingq.app

import com.openlingq.app.data.ApiJson
import com.openlingq.app.data.Reader
import com.openlingq.app.data.Sentence
import com.openlingq.app.data.TermStatus
import com.openlingq.app.data.TermView
import com.openlingq.app.reading.LessonText
import com.openlingq.app.reading.Selection
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class LessonTextTest {
    private fun fixture(name: String) = javaClass.getResource("/fixtures/$name")!!.readText()

    private val reader = ApiJson.decodeFromString(Reader.serializer(), fixture("reader-text.json"))
    private val text = LessonText(reader.sentences, reader.lesson.language, reader.language.spaceless)

    @Test
    fun groupsSentencesByParagraph() {
        assertEquals(reader.sentences.map { it.paragraph }.distinct().size, text.blocks.size)
        assertEquals(2, text.blocks.first().sentences.size)
    }

    @Test
    fun timedLessonsGetOneBlockPerSentence() {
        val timed = listOf(
            Sentence(1, 0, 0, "Hola.", startMs = 0, endMs = 1000),
            Sentence(2, 1, 0, "Adiós.", startMs = 1000, endMs = 2000),
        )
        val lesson = LessonText(timed, "es", spaceless = false)
        assertEquals(2, lesson.blocks.size)
        assertEquals(1, lesson.sentenceAt(1500))
        assertNull(lesson.sentenceAt(2500))
    }

    @Test
    fun wordsNotInTermsAreNew() {
        val terms = mapOf("zorro" to TermView(1, "zorro", TermStatus.Learning), "tarde" to TermView(2, "tarde", TermStatus.Known))
        val newWords = text.newWords(terms)
        assertTrue("una" in newWords)
        assertTrue("zorro" !in newWords && "tarde" !in newWords)
        assertEquals(text.uniqueWords.size - 2, newWords.size)
        assertEquals(100 / text.uniqueWords.size, text.knownShare(terms))
    }

    @Test
    fun selectionsJoinWordsIntoPhrases() {
        // "Una tarde de verano, ..." — tokens 0, 2, 4 are the first three words.
        val selection = Selection(sentence = 0, start = 0, end = 0)
        val phrase = text.extend(text.extend(selection)!!)!!
        assertEquals("una tarde de", text.textOf(phrase))
        assertEquals("Una tarde de", text.phraseOf(phrase))

        val saved = TermView(9, "una tarde", TermStatus.Learning)
        val matches = text.phraseMatches(text.sentences[0], text.phrases(mapOf(saved.text to saved)))
        assertEquals(setOf(0, 2), matches.keys)
    }

    @Test
    fun minedPhrasesKeepThePunctuationBetweenWords() {
        val lesson = LessonText(listOf(Sentence(1, 0, 0, "Sí, claro que sí.")), "es", spaceless = false)
        val selection = lesson.extend(Selection(0, 0, 0))!!
        assertEquals("sí claro", lesson.textOf(selection))
        assertEquals("Sí, claro", lesson.phraseOf(selection))
    }

    @Test
    fun spacelessLanguagesJoinPhrasesWithoutSpaces() {
        val lesson = LessonText(listOf(Sentence(1, 0, 0, "私は猫が好きです。")), "ja", spaceless = true)
        val first = Selection(0, 0, 0)
        val two = lesson.extend(first)!!
        assertTrue(lesson.textOf(two).none { it == ' ' })
    }
}
