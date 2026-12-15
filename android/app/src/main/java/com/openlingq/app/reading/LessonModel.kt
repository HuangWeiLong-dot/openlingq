package com.openlingq.app.reading

import com.openlingq.app.data.Sentence
import com.openlingq.app.data.TermStatus
import com.openlingq.app.data.TermView

/** How the reader shows a word: new means the user hasn't marked it yet. */
enum class WordStatus { New, Learning, Known, Ignored }

fun TermStatus.asWordStatus() = when (this) {
    TermStatus.Learning -> WordStatus.Learning
    TermStatus.Known -> WordStatus.Known
    TermStatus.Ignored -> WordStatus.Ignored
}

fun Map<String, TermView>.statusOf(key: String): WordStatus = get(key)?.status?.asWordStatus() ?: WordStatus.New

data class TokenizedSentence(val index: Int, val sentence: Sentence, val tokens: List<Token>)

/** One block of text in the reader: a paragraph, or a single sentence when the lesson is timed. */
data class Block(val sentences: List<TokenizedSentence>)

/** Selected words: token indexes of the first and last word in one sentence. */
data class Selection(val sentence: Int, val start: Int, val end: Int)

/** A lesson split into words, with what the reader derives from them. */
class LessonText(sentences: List<Sentence>, language: String, val spaceless: Boolean) {
    private val tokenizer = Tokenizer(language)

    val joiner = if (spaceless) "" else " "
    val timed = sentences.any { it.startMs != null }
    val sentences: List<TokenizedSentence> =
        sentences.mapIndexed { index, sentence -> TokenizedSentence(index, sentence, tokenizer.tokenize(sentence.text)) }

    val blocks: List<Block> = buildList {
        var current = mutableListOf<TokenizedSentence>()
        for (item in this@LessonText.sentences) {
            val previous = current.lastOrNull()
            if (previous != null && (timed || previous.sentence.paragraph != item.sentence.paragraph)) {
                add(Block(current))
                current = mutableListOf()
            }
            current += item
        }
        if (current.isNotEmpty()) add(Block(current))
    }

    val uniqueWords: List<String> = this.sentences.flatMap { s -> s.tokens.filter { it.isWord }.map { it.key } }.distinct()

    fun newWords(terms: Map<String, TermView>) = uniqueWords.filter { terms.statusOf(it) == WordStatus.New }

    /** The share of words marked known or ignored, as a percentage. */
    fun knownShare(terms: Map<String, TermView>): Int {
        if (uniqueWords.isEmpty()) return 0
        val settled = uniqueWords.count { terms.statusOf(it).let { s -> s == WordStatus.Known || s == WordStatus.Ignored } }
        return settled * 100 / uniqueWords.size
    }

    /** The text a selection saves under: its words' keys joined like the language writes them. */
    fun textOf(selection: Selection): String = sentences[selection.sentence].tokens
        .subList(selection.start, selection.end + 1)
        .filter { it.isWord }
        .joinToString(joiner) { it.key }

    /** The selected words exactly as the sentence writes them, with what lies between them. */
    fun phraseOf(selection: Selection): String = sentences[selection.sentence].tokens
        .subList(selection.start, selection.end + 1)
        .joinToString("") { it.text }

    fun phrases(terms: Map<String, TermView>): List<TermView> =
        terms.values.filter { term -> tokenizer.tokenize(term.text).count { it.isWord } > 1 }

    /** For each word token of a sentence that's part of a saved phrase, that phrase. */
    fun phraseMatches(sentence: TokenizedSentence, phrases: List<TermView>): Map<Int, TermView> {
        if (phrases.isEmpty()) return emptyMap()
        val byText = phrases.associateBy { it.text }
        val words = sentence.tokens.withIndex().filter { it.value.isWord }
        val matches = mutableMapOf<Int, TermView>()
        for (i in words.indices) {
            val text = StringBuilder(words[i].value.key)
            for (j in i + 1 until minOf(words.size, i + 8)) {
                text.append(joiner).append(words[j].value.key)
                val phrase = byText[text.toString()] ?: continue
                for (k in i..j) matches[words[k].index] = phrase
            }
        }
        return matches
    }

    /** The selection grown to the next word in its sentence, or null at the sentence's end. */
    fun extend(selection: Selection): Selection? {
        val tokens = sentences[selection.sentence].tokens
        val next = (selection.end + 1 until tokens.size).firstOrNull { tokens[it].isWord } ?: return null
        return selection.copy(end = next)
    }

    /** The index of the sentence playing at a position, for timed lessons. */
    fun sentenceAt(positionMs: Long): Int? = sentences.indexOfLast { s ->
        val start = s.sentence.startMs ?: return@indexOfLast false
        val end = s.sentence.endMs ?: Long.MAX_VALUE
        positionMs >= start && positionMs < end
    }.takeIf { it >= 0 }
}
