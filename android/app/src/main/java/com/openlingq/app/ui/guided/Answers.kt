package com.openlingq.app.ui.guided

/** One side of a matching exercise: the words in the course's language, or their meanings. */
enum class Side { Word, Meaning }

/**
 * A matching exercise being played: pick a word, then its meaning, in either
 * order. A right pair stays matched; a wrong one counts as a mistake. Once all
 * are matched, [done] is true and [matched] and [mistakes] are the answer.
 */
data class MatchBoard(
    val pairs: List<Pair<String, String>>,
    val selected: Pair<Side, String>? = null,
    val matched: List<Pair<String, String>> = emptyList(),
    val mistakes: Int = 0,
    /** The last wrong pair, to say aloud. */
    val miss: Pair<String, String>? = null,
) {
    val done get() = pairs.isNotEmpty() && matched.size == pairs.size

    fun isMatched(side: Side, text: String) = matched.any { (if (side == Side.Word) it.first else it.second) == text }

    fun choose(side: Side, text: String): MatchBoard {
        if (done || isMatched(side, text)) return this
        val chosen = selected
        if (chosen == null || chosen.first == side) return copy(selected = side to text, miss = null)
        val pair = if (side == Side.Meaning) chosen.second to text else text to chosen.second
        return if (pair in pairs) copy(selected = null, matched = matched + pair, miss = null)
        else copy(selected = null, mistakes = mistakes + 1, miss = pair)
    }
}

/** A sentence built from tiles: indices into the tiles, in the order tapped. */
data class WordBank(val tiles: List<String>, val chosen: List<Int> = emptyList()) {
    val sentence get() = chosen.joinToString(" ") { tiles[it] }

    fun add(index: Int) = if (index in chosen || index !in tiles.indices) this else copy(chosen = chosen + index)

    fun removeAt(position: Int) = copy(chosen = chosen.filterIndexed { i, _ -> i != position })
}

/** A stable shuffle, so a pair's two halves don't line up. */
fun <T> stableShuffle(items: List<T>, seed: Long): List<T> {
    val out = items.toMutableList()
    var state = if (seed == 0L) 1L else seed
    for (i in out.size - 1 downTo 1) {
        state = (state * 1103515245 + 12345) % 2147483648
        val j = (state % (i + 1)).toInt()
        val swap = out[i]
        out[i] = out[j]
        out[j] = swap
    }
    return out
}

/** Splits a gap sentence at its `___`. */
fun splitGap(text: String): Pair<String, String> {
    val at = text.indexOf("___")
    return if (at < 0) text to "" else text.substring(0, at) to text.substring(at + 3)
}

/** Why a near miss passed, as the answer's `note` says. */
enum class Note { None, Typo, Accent, Spelling, Speech, Match }

/** Reads an answer's note; one this app doesn't know yet is shown as no note, with the answer as written. */
fun noteOf(note: String): Note = when (note) {
    "typo" -> Note.Typo
    "accent" -> Note.Accent
    "spelling" -> Note.Spelling
    "speech" -> Note.Speech
    "match" -> Note.Match
    else -> Note.None
}
