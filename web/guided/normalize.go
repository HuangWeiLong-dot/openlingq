package guided

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Key is the form answers are compared in: lowercase, without punctuation,
// with one kind of apostrophe and single spaces. Stress marks never count
// (молоко́ is молоко), Russian ё matches е, German ä matches ae, and English
// contractions match their long forms (I'm is I am). In Latin, macrons and
// breves never count (rosā is rosa), and i matches j and u matches v, as
// editions write them either way (Iūlia is Julia, uīnum is vinum). A
// capital Σ at the end of a word lowers to ς, as Greek writes it (ΟΔΟΣ is
// οδος).
func Key(text, language string) string {
	runes := []rune(norm.NFD.String(text))

	var b strings.Builder
	var previous rune
	for i, r := range runes {
		switch {
		case r == '\u0301' || r == '\u0300':
			if isCyrillic(previous) {
				continue
			}
			b.WriteRune(r)
		case (r == '\u0304' || r == '\u0306') && language == "la" && isLatin(previous):
			continue
		case isApostrophe(r):
			b.WriteRune('\'')
		case r == '-' || r == '‐' || r == '‑':
			b.WriteRune(' ')
		case unicode.IsPunct(r) || unicode.IsSymbol(r) || unicode.IsSpace(r):
			b.WriteRune(' ')
		case r == 'Σ' && isGreek(previous) && !letterFollows(runes[i+1:]):
			b.WriteRune('ς')
		default:
			b.WriteRune(unicode.ToLower(r))
		}
		if !unicode.Is(unicode.Mn, r) {
			previous = r
		}
	}

	key := norm.NFC.String(b.String())
	words := strings.Fields(key)
	for i, word := range words {
		words[i] = strings.Trim(word, "'")
	}
	key = strings.Join(strings.Fields(strings.Join(words, " ")), " ")

	switch language {
	case "ru":
		key = strings.ReplaceAll(key, "ё", "е")
	case "de":
		key = strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss").Replace(key)
	case "en":
		key = expandContractions(key)
	case "la":
		key = strings.NewReplacer("j", "i", "v", "u").Replace(key)
	}

	return key
}

// Bare drops the accents of Latin and Greek letters from a key (está →
// esta, καλός → καλος, Ελλάδα → Ελλαδα, προϊόν → προιον), so an answer that
// differs only by them can be told apart from a wrong one. German umlauts,
// written ae, oe and ue by Key, lose their e, and Greek final ς is σ, so
// καλόσ typed with the inner sigma is a slip of spelling too.
func Bare(key, language string) string {
	if language == "de" {
		key = strings.NewReplacer("ae", "a", "oe", "o", "ue", "u").Replace(key)
	}

	var b strings.Builder
	var base rune
	for _, r := range norm.NFD.String(key) {
		if unicode.Is(unicode.Mn, r) {
			if !isLatin(base) && !isGreek(base) {
				b.WriteRune(r)
			}

			continue
		}
		if r == 'ς' {
			r = 'σ'
		}
		base = r
		b.WriteRune(r)
	}

	return norm.NFC.String(b.String())
}

// Words splits text into the words the reader would show, normalized as Key
// does but without folding: apostrophes inside a word keep it whole (l'acqua),
// hyphens split it.
func Words(text, language string) []string {
	key := Key(text, "")
	if language == "ru" {
		key = strings.ReplaceAll(key, "ё", "е")
	}

	var words []string
	for _, field := range strings.Fields(key) {
		if strings.IndexFunc(field, unicode.IsLetter) < 0 {
			continue
		}
		words = append(words, field)
	}

	return words
}

func isApostrophe(r rune) bool {
	return strings.ContainsRune("'’ʼ‘`´ʹ", r)
}

func isCyrillic(r rune) bool {
	return unicode.Is(unicode.Cyrillic, r)
}

func isGreek(r rune) bool {
	return unicode.Is(unicode.Greek, r)
}

// letterFollows reports whether the next character that is not a combining
// mark is a letter.
func letterFollows(rest []rune) bool {
	for _, r := range rest {
		if !unicode.Is(unicode.Mn, r) {
			return unicode.IsLetter(r)
		}
	}

	return false
}

func isLatin(r rune) bool {
	return unicode.Is(unicode.Latin, r)
}

var contractions = strings.NewReplacer(
	"i'm ", "i am ",
	"you're ", "you are ",
	"we're ", "we are ",
	"they're ", "they are ",
	"he's ", "he is ",
	"she's ", "she is ",
	"it's ", "it is ",
	"that's ", "that is ",
	"what's ", "what is ",
	"where's ", "where is ",
	"who's ", "who is ",
	"there's ", "there is ",
	"how's ", "how is ",
	"i've ", "i have ",
	"you've ", "you have ",
	"we've ", "we have ",
	"they've ", "they have ",
	"i'll ", "i will ",
	"you'll ", "you will ",
	"he'll ", "he will ",
	"she'll ", "she will ",
	"we'll ", "we will ",
	"they'll ", "they will ",
	"i'd ", "i would ",
	"you'd ", "you would ",
	"don't ", "do not ",
	"doesn't ", "does not ",
	"didn't ", "did not ",
	"isn't ", "is not ",
	"aren't ", "are not ",
	"wasn't ", "was not ",
	"weren't ", "were not ",
	"haven't ", "have not ",
	"hasn't ", "has not ",
	"won't ", "will not ",
	"wouldn't ", "would not ",
	"can't ", "cannot ",
	"couldn't ", "could not ",
	"shouldn't ", "should not ",
	"let's ", "let us ",
)

func expandContractions(key string) string {
	expanded := contractions.Replace(key + " ")

	return strings.TrimSpace(strings.ReplaceAll(expanded, "can not", "cannot"))
}
