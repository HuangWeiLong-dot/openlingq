package com.openlingq.app.reading

import android.icu.text.BreakIterator
import android.icu.util.ULocale

/** A word, or the spaces and punctuation between words. */
data class Token(
    val text: String,
    /** The lowercased form words are saved under; empty for non-words. */
    val key: String,
    val isWord: Boolean,
)

private val edges = Regex("""^[\p{P}\p{S}\p{Z}\s]+|[\p{P}\p{S}\p{Z}\s]+$""")
private val spaces = Regex("""[\p{Z}\s]+""")

/** The form a word is saved under, as the web's normalize() in lib/tokenize.ts. */
fun normalize(text: String): String = text.replace(edges, "").replace(spaces, " ").lowercase()

private fun hasLetterOrNumber(text: String): Boolean = text.codePoints().anyMatch { cp ->
    Character.isLetter(cp) || when (Character.getType(cp).toByte()) {
        Character.DECIMAL_DIGIT_NUMBER, Character.LETTER_NUMBER, Character.OTHER_NUMBER -> true
        else -> false
    }
}

/**
 * Splits text into words and what lies between them with ICU's dictionary
 * based word breaker, so Japanese, Chinese and Thai, which don't put spaces
 * between words, split into real words. Mirrors the web's tokenize().
 */
class Tokenizer(language: String) {
    private val iterator: BreakIterator = BreakIterator.getWordInstance(ULocale.forLanguageTag(language))

    fun tokenize(text: String): List<Token> {
        iterator.setText(text)
        val tokens = mutableListOf<Token>()
        var start = iterator.first()
        var end = iterator.next()
        while (end != BreakIterator.DONE) {
            val part = text.substring(start, end)
            // Rule statuses from 100 up are numbers, letters, kana and ideographs: "word-like".
            val isWord = iterator.ruleStatus >= BreakIterator.WORD_NUMBER && hasLetterOrNumber(part)
            tokens += Token(part, if (isWord) normalize(part) else "", isWord)
            start = end
            end = iterator.next()
        }
        return tokens
    }
}
