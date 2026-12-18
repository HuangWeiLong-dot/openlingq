package com.openlingq.app

import com.openlingq.app.ui.guided.MatchBoard
import com.openlingq.app.ui.guided.Note
import com.openlingq.app.ui.guided.Side
import com.openlingq.app.ui.guided.WordBank
import com.openlingq.app.ui.guided.noteOf
import com.openlingq.app.ui.guided.splitGap
import com.openlingq.app.ui.guided.stableShuffle
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class GuidedAnswersTest {
    private val pairs = listOf("hola" to "hello", "adiós" to "goodbye", "gracias" to "thank you")

    @Test
    fun matchingAWordThenItsMeaning() {
        var board = MatchBoard(pairs)
        board = board.choose(Side.Word, "hola")
        assertEquals(Side.Word to "hola", board.selected)
        board = board.choose(Side.Meaning, "hello")
        assertEquals(listOf("hola" to "hello"), board.matched)
        assertNull(board.selected)
        assertTrue(board.isMatched(Side.Word, "hola"))
        assertTrue(board.isMatched(Side.Meaning, "hello"))
    }

    @Test
    fun aMeaningFirstWorksToo() {
        val board = MatchBoard(pairs).choose(Side.Meaning, "goodbye").choose(Side.Word, "adiós")
        assertEquals(listOf("adiós" to "goodbye"), board.matched)
    }

    @Test
    fun aWrongPairCountsAsAMistakeAndIsUndone() {
        val board = MatchBoard(pairs).choose(Side.Word, "hola").choose(Side.Meaning, "goodbye")
        assertEquals(1, board.mistakes)
        assertEquals("hola" to "goodbye", board.miss)
        assertTrue(board.matched.isEmpty())
        assertNull(board.selected)
    }

    @Test
    fun pickingTheSameSideAgainChangesTheSelection() {
        val board = MatchBoard(pairs).choose(Side.Word, "hola").choose(Side.Word, "gracias")
        assertEquals(Side.Word to "gracias", board.selected)
        assertEquals(0, board.mistakes)
    }

    @Test
    fun allMatchedIsDoneAndMatchedOnesCantBePickedAgain() {
        var board = MatchBoard(pairs)
        pairs.forEach { (word, meaning) -> board = board.choose(Side.Word, word).choose(Side.Meaning, meaning) }
        assertTrue(board.done)
        assertEquals(board, board.choose(Side.Word, "hola"))
        assertFalse(MatchBoard(emptyList()).done)
    }

    @Test
    fun wordBankBuildsAndUnbuildsTheSentence() {
        var bank = WordBank(listOf("llamo", "Me", "Ana", "te"))
        bank = bank.add(1).add(0).add(2)
        assertEquals("Me llamo Ana", bank.sentence)
        assertEquals(bank, bank.add(1))
        bank = bank.removeAt(1)
        assertEquals("Me Ana", bank.sentence)
        assertEquals("Me Ana llamo", bank.add(0).sentence)
    }

    @Test
    fun repeatedTilesAreTheirOwn() {
        val bank = WordBank(listOf("no", "no", "sé")).add(0).add(1)
        assertEquals("no no", bank.sentence)
    }

    @Test
    fun theShuffleIsStableAndKeepsEveryItem() {
        val items = (1..6).toList()
        val once = stableShuffle(items, 42)
        assertEquals(once, stableShuffle(items, 42))
        assertEquals(items.toSet(), once.toSet())
        assertNotEquals(stableShuffle(items, 42), stableShuffle(items, 42 * 7 + 3))
    }

    @Test
    fun gapsSplitAtTheMarker() {
        assertEquals("Me " to " Lucía.", splitGap("Me ___ Lucía."))
        assertEquals("" to " es mi amiga.", splitGap("___ es mi amiga."))
        assertEquals("Sin hueco" to "", splitGap("Sin hueco"))
    }

    @Test
    fun notesTheAppKnowsAndOnesItDoesnt() {
        assertEquals(Note.Spelling, noteOf("spelling"))
        assertEquals(Note.Accent, noteOf("accent"))
        assertEquals(Note.Typo, noteOf("typo"))
        assertEquals(Note.Speech, noteOf("speech"))
        assertEquals(Note.Match, noteOf("match"))
        assertEquals(Note.None, noteOf(""))
        // A note added on the server later reads as no note, so the answer shows as the right answer.
        assertEquals(Note.None, noteOf("word_order"))
    }
}
