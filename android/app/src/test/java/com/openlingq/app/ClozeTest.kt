package com.openlingq.app

import com.openlingq.app.data.MinedSentence
import com.openlingq.app.data.Term
import com.openlingq.app.data.TermStatus
import com.openlingq.app.reading.Gap
import com.openlingq.app.reading.gap
import com.openlingq.app.reading.gapOf
import com.openlingq.app.reading.reviewSentence
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class ClozeTest {
    private fun sentence(id: Long, text: String = "Sentence $id.", phrase: String = "Sentence") =
        MinedSentence(id = id, termId = 1, text = text, phrase = phrase)

    private fun card(reps: Int, vararg sentences: MinedSentence) =
        Term(1, "es", "echar de menos", TermStatus.Learning, srsReps = reps, sentences = sentences.toList())

    @Test
    fun cardsWithoutSentencesHaveNone() {
        assertNull(card(3).reviewSentence())
    }

    @Test
    fun sentencesTakeTurnsInTheOrderTheyWereSaved() {
        val first = sentence(4)
        val second = sentence(9)
        val third = sentence(12)
        // Sent out of order: the turn follows the ids.
        val sentences = arrayOf(third, first, second)
        assertEquals(first, card(0, *sentences).reviewSentence())
        assertEquals(second, card(1, *sentences).reviewSentence())
        assertEquals(third, card(2, *sentences).reviewSentence())
        assertEquals(first, card(3, *sentences).reviewSentence())
        assertEquals(second, card(7, *sentences).reviewSentence())
    }

    @Test
    fun theGapHidesThePhraseAsWritten() {
        val mined = sentence(1, "Te echo de menos, Ana.", "echo de menos")
        assertEquals(Gap("Te ", "echo de menos", ", Ana."), mined.gap())
        assertEquals(Gap("", "Sí, claro", " que sí."), gapOf("Sí, claro que sí.", "Sí, claro"))
    }

    @Test
    fun noGapWhenThePhraseIsMissing() {
        assertNull(sentence(1, "Te extraño, Ana.", "echo de menos").gap())
        // Matching is exact, as the server stores the phrase as the sentence writes it.
        assertNull(gapOf("Te echo de menos.", "Echo de menos"))
        assertNull(gapOf("Te echo de menos.", ""))
    }
}
