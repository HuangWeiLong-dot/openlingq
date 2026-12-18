package guided

import (
	"slices"
	"strings"
)

// Lexicon looks words up in a course's glossary. An entry is found by its
// text and its other spellings, in any case unless the entry is
// case-sensitive. A word that starts a sentence may be any case of its entry
// (Sie may be sie), and a Greek word in capitals is found without its tonos,
// since capitals drop it (ΤΑΞΙ is ταξί).
type Lexicon struct {
	language string
	plain    map[string]Word
	cased    map[string]Word
	// anyCase holds the case-sensitive entries by their lowercase key.
	anyCase map[string][]Word
	// bare holds the Greek entries by their key without tonos.
	bare map[string][]Word
}

func NewLexicon(language string, words []Word) Lexicon {
	l := Lexicon{language: language, plain: map[string]Word{}, cased: map[string]Word{}, anyCase: map[string][]Word{}, bare: map[string][]Word{}}
	for _, word := range words {
		l.Add(word)
	}

	return l
}

// Add puts an entry in the lexicon, under each of its spellings.
func (l Lexicon) Add(word Word) {
	for _, spelling := range word.Spellings() {
		key := Key(spelling, l.language)
		if key == "" {
			continue
		}
		if word.CaseSensitive {
			l.cased[CasedKey(spelling, l.language)] = word
			l.anyCase[key] = appendWord(l.anyCase[key], word, l.language)
		} else {
			l.plain[key] = word
		}
		if l.language == "el" {
			l.bare[bare(key, l.language)] = appendWord(l.bare[bare(key, l.language)], word, l.language)
		}
	}
}

// Entry is the entry a course file names, in a lesson's words or a lemma:
// written as the entry is, capitals included.
func (l Lexicon) Entry(text string) (Word, bool) {
	if word, ok := l.cased[CasedKey(text, l.language)]; ok {
		return word, true
	}
	word, ok := l.plain[Key(text, l.language)]

	return word, ok
}

// Find returns the entries a word or phrase of a text can be, the likeliest
// first. initial says it starts a sentence.
func (l Lexicon) Find(text string, initial bool) []Word {
	var found []Word
	key := Key(text, l.language)
	if key == "" {
		return nil
	}
	if word, ok := l.cased[CasedKey(text, l.language)]; ok {
		found = append(found, word)
	}
	if word, ok := l.plain[key]; ok && (len(found) == 0 || initial) {
		found = appendWord(found, word, l.language)
	}
	capitals := inCapitals(text)
	if initial || capitals {
		for _, word := range l.anyCase[key] {
			found = appendWord(found, word, l.language)
		}
	}
	if l.language == "el" && capitals {
		for _, word := range l.bare[bare(key, l.language)] {
			found = appendWord(found, word, l.language)
		}
	}

	return found
}

// Has reports whether text is an entry, or a spelling of one, in any case.
func (l Lexicon) Has(text string) bool {
	key := Key(text, l.language)
	_, ok := l.plain[key]

	return ok || len(l.anyCase[key]) > 0
}

func appendWord(words []Word, word Word, language string) []Word {
	if slices.ContainsFunc(words, func(w Word) bool { return w.ID(language) == word.ID(language) }) {
		return words
	}

	return append(words, word)
}

// inCapitals reports whether every letter of text is a capital, with at
// least two letters.
func inCapitals(text string) bool {
	return Token{Cased: text}.Capitals()
}

// phrases finds the entries of a text's tokens, longest phrases first (up to
// four words), each token in at most one. It calls found for each match with
// the tokens it covers and the entries they can be.
func (l Lexicon) phrases(tokens []Token, found func(from, to int, words []Word)) {
	used := make([]bool, len(tokens))
	for size := min(4, len(tokens)); size >= 1; size-- {
		for i := 0; i+size <= len(tokens); i++ {
			if slices.Contains(used[i:i+size], true) {
				continue
			}
			parts := make([]string, size)
			for j := range size {
				parts[j] = tokens[i+j].Cased
			}
			words := l.Find(strings.Join(parts, " "), tokens[i].Initial)
			if len(words) == 0 {
				continue
			}
			for j := i; j < i+size; j++ {
				used[j] = true
			}
			found(i, i+size, words)
		}
	}
}
