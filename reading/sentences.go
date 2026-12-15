// Package reading turns raw text, HTML and subtitles into the paragraphs and
// sentences a lesson is made of.
package reading

import (
	"strings"
	"unicode"
)

// Paragraphs splits text on line breaks, dropping blank lines.
func Paragraphs(text string) []string {
	var paragraphs []string
	for line := range strings.SplitSeq(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if line = collapseSpaces(line); line != "" {
			paragraphs = append(paragraphs, line)
		}
	}

	return paragraphs
}

// Sentences splits a paragraph after sentence-ending punctuation. Latin
// punctuation ends a sentence only before a space, so "3.5" and "U.S." stay
// whole, while CJK punctuation ends one right away.
func Sentences(paragraph string) []string {
	runes := []rune(collapseSpaces(paragraph))

	var sentences []string
	start := 0
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if !isTerminal(r) {
			continue
		}

		end := i + 1
		for end < len(runes) && (isTerminal(runes[end]) || isClosing(runes[end])) {
			end++
		}

		if isWideTerminal(r) || end == len(runes) || unicode.IsSpace(runes[end]) {
			if sentence := strings.TrimSpace(string(runes[start:end])); sentence != "" {
				sentences = append(sentences, sentence)
			}
			start = end
		}
		i = end - 1
	}

	if rest := strings.TrimSpace(string(runes[start:])); rest != "" {
		sentences = append(sentences, rest)
	}

	return sentences
}

// Normalize returns the key a word or phrase is stored under: lowercase, with
// surrounding punctuation and repeated spaces removed.
func Normalize(term string) string {
	term = strings.TrimFunc(term, func(r rune) bool {
		return unicode.IsPunct(r) || unicode.IsSpace(r) || unicode.IsSymbol(r)
	})

	return strings.ToLower(collapseSpaces(term))
}

func isTerminal(r rune) bool {
	return strings.ContainsRune(".!?…", r) || isWideTerminal(r)
}

func isWideTerminal(r rune) bool {
	return strings.ContainsRune("。！？｡", r)
}

func isClosing(r rune) bool {
	return strings.ContainsRune(`"'”’»)]」』）`, r)
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
