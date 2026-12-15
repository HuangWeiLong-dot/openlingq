package com.openlingq.app

import com.openlingq.app.reading.normalize
import org.junit.Assert.assertEquals
import org.junit.Test

class NormalizeTest {
    @Test
    fun lowercasesAndStripsSurroundingPunctuation() {
        assertEquals("hola", normalize("¡Hola!"))
        assertEquals("seguro", normalize("«Seguro"))
        assertEquals("verdes", normalize("verdes.»"))
    }

    @Test
    fun stripsFrenchSpacedPunctuationIncludingNoBreakSpaces() {
        assertEquals("mot", normalize("« mot »"))
        assertEquals("ça va", normalize("  Ça   va ?  "))
    }

    @Test
    fun keepsPunctuationInsideWords() {
        assertEquals("l’homme", normalize("L’homme"))
        assertEquals("aujourd'hui", normalize("Aujourd'hui,"))
        assertEquals("e-mail", normalize("(e-mail)"))
    }

    @Test
    fun leavesScriptsWithoutCaseAlone() {
        assertEquals("猫", normalize("猫。"))
        assertEquals("كتاب", normalize("كتاب؟"))
    }
}
