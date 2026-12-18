// Package reading turns raw text, HTML and subtitles into the paragraphs and
// sentences a lesson is made of.
package reading

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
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
// surrounding punctuation, repeated spaces and the marks written for learners
// removed, so молоко́ is the same word as молоко and rosā as rosa.
func Normalize(term string) string {
	term = strings.TrimFunc(term, func(r rune) bool {
		return unicode.IsPunct(r) || unicode.IsSpace(r) || unicode.IsSymbol(r)
	})

	return strings.ToLower(collapseSpaces(StripStress(term)))
}

// StripStress removes the marks that only guide a learner's pronunciation:
// the acute and grave stress marks over Cyrillic vowels, and the macrons
// that mark long vowels in Latin. Real texts mostly leave them out. Other
// accents, like Spanish ones, are letters and stay.
func StripStress(text string) string {
	if !strings.ContainsAny(text, "\u0301\u0300\u0304ѐѝāēīōūȳĀĒĪŌŪȲ") {
		return text
	}

	var b strings.Builder
	var previous rune
	for _, r := range norm.NFD.String(text) {
		if (r == '\u0301' || r == '\u0300') && unicode.Is(unicode.Cyrillic, previous) {
			continue
		}
		if r == '\u0304' && strings.ContainsRune("aeiouyAEIOUY", previous) {
			continue
		}
		if !unicode.Is(unicode.Mn, r) {
			previous = r
		}
		b.WriteRune(r)
	}

	return norm.NFC.String(b.String())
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
