package com.openlingq.app.reading

import com.openlingq.app.data.MinedSentence
import com.openlingq.app.data.Term

/** A sentence split around the phrase in it, to hide or highlight the phrase. */
data class Gap(val before: String, val phrase: String, val after: String)

/** [text] split around the first [phrase] in it; null when it doesn't contain the phrase. */
fun gapOf(text: String, phrase: String): Gap? {
    if (phrase.isEmpty()) return null
    val at = text.indexOf(phrase)
    if (at < 0) return null
    return Gap(text.substring(0, at), phrase, text.substring(at + phrase.length))
}

fun MinedSentence.gap(): Gap? = gapOf(text, phrase)

/** The sentence to review a card with: its sentences take turns, one per repetition, in the order they were saved. */
fun Term.reviewSentence(): MinedSentence? {
    if (sentences.isEmpty()) return null
    return sentences.sortedBy { it.id }[Math.floorMod(srsReps, sentences.size)]
}
