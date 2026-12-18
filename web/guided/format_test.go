package guided_test

import (
	"slices"
	"strings"
	"testing"

	"app/guided"
)

func number(n int) *int { return &n }

var german = guided.Course{
	ID: "de-en", Language: "de", From: "en",
	Units: []guided.Unit{{Words: []guided.Word{
		{Text: "gern", Gloss: "gladly", Also: []string{"gerne"}},
		{Text: "geht's", Gloss: "it goes", Also: []string{"gehts"}},
		{Text: "Sie", Gloss: "you (formal)", CaseSensitive: true},
		{Text: "sie", Gloss: "she; they"},
		{Text: "Essen", Gloss: "food; a meal", CaseSensitive: true},
		{Text: "essen", Gloss: "to eat", CaseSensitive: true},
		{Text: "schön", Gloss: "beautiful; nice", StrictAccents: true},
		{Text: "schon", Gloss: "already"},
		{Text: "drei", Gloss: "three", Number: number(3)},
		{Text: "zwanzig", Gloss: "twenty", Number: number(20)},
		{Text: "Tee", Gloss: "tea"},
	}}},
}

func TestARejectedWordIsNeverATypo(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "The dress is long.", Answers: []string{"El vestido es largo."}}

	expect(t, check(t, spanish, e, guided.Answer{Text: "El vestido es larga"}), guided.NearMiss, guided.NoteTypo)
	e.Reject = []string{"larga", "[la|una] vestido"}
	expect(t, check(t, spanish, e, guided.Answer{Text: "El vestido es larga"}), guided.Wrong, "")
	expect(t, check(t, spanish, e, guided.Answer{Text: "El vestido es lárga"}), guided.Wrong, "")
	expect(t, check(t, spanish, e, guided.Answer{Text: "El vestido es lago"}), guided.NearMiss, guided.NoteTypo)
	expect(t, check(t, spanish, e, guided.Answer{Text: "El vestido es largo"}), guided.Correct, "")

	gap := guided.Exercise{Type: guided.Gap, Text: "Ella ___ en casa.", Answers: []string{"está"}, Reject: []string{"esta"}}
	expect(t, check(t, spanish, gap, guided.Answer{Text: "esta"}), guided.Wrong, "")
}

func TestOtherSpellingsAreAcceptedWhereverTheMainOneIs(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "I like drinking tea.", Answers: []string{"Ich trinke gern Tee."}}

	expect(t, check(t, german, e, guided.Answer{Text: "ich trinke gerne Tee"}), guided.Correct, "")
	expect(t, check(t, german, e, guided.Answer{Text: "ich trinke gern Tee"}), guided.Correct, "")
	e.Answers = []string{"Wie geht's?"}
	expect(t, check(t, german, e, guided.Answer{Text: "Wie gehts"}), guided.Correct, "")
	expect(t, check(t, german, e, guided.Answer{Text: "Wie geht’s"}), guided.Correct, "")

	glossary := german.Glossary()
	if found := glossary.Find("gerne", false); len(found) != 1 || found[0].Text != "gern" {
		t.Errorf("gerne finds %v", found)
	}
}

func TestCaseSensitiveEntriesAreTwoWords(t *testing.T) {
	glossary := german.Glossary()
	texts := func(words []guided.Word) []string {
		var out []string
		for _, w := range words {
			out = append(out, w.Text)
		}
		return out
	}

	for _, c := range []struct {
		text    string
		initial bool
		want    []string
	}{
		{"Sie", false, []string{"Sie"}},
		{"sie", false, []string{"sie"}},
		{"Sie", true, []string{"Sie", "sie"}},
		{"SIE", false, []string{"sie", "Sie"}},
		{"Essen", false, []string{"Essen"}},
		{"essen", false, []string{"essen"}},
		{"Essen", true, []string{"Essen", "essen"}},
	} {
		if got := texts(glossary.Find(c.text, c.initial)); !slices.Equal(got, c.want) {
			t.Errorf("Find(%q, %v) = %q, want %q", c.text, c.initial, got, c.want)
		}
	}
	if word, ok := glossary.Entry("Sie"); !ok || word.Gloss != "you (formal)" {
		t.Errorf("Entry(Sie) = %v", word)
	}

	view := guided.NewView(german, glossary, nil, guided.Exercise{Type: guided.Translate, Prompt: "Sie essen, und sie essen.", Answers: []string{"x"}}, 1)
	var shown []string
	for _, w := range view.Words {
		shown = append(shown, w.Text)
	}
	if want := []string{"Sie", "sie", "essen"}; !slices.Equal(shown, want) {
		t.Errorf("glosses = %q, want %q", shown, want)
	}
}

func TestGreekCapitalsFindTheirWordWithoutTonos(t *testing.T) {
	course := greek
	course.Units = []guided.Unit{{Words: append(slices.Clone(greek.Units[0].Words), guided.Word{Text: "ταξί", Gloss: "taxi"})}}
	glossary := course.Glossary()

	if found := glossary.Find("ΤΑΞΙ", false); len(found) != 1 || found[0].Text != "ταξί" {
		t.Errorf("ΤΑΞΙ finds %v", found)
	}
	if found := glossary.Find("ΠΟΥ", false); len(found) != 2 {
		t.Errorf("ΠΟΥ finds %v, want both που and πού", found)
	}
	if found := glossary.Find("ταξι", false); len(found) != 0 {
		t.Errorf("ταξι in lower case without its tonos finds %v", found)
	}
}

func TestStrictAccentsMakeAMinimalPairWrong(t *testing.T) {
	italian := guided.Course{ID: "it-en", Language: "it", From: "en", Units: []guided.Unit{{Words: []guided.Word{
		{Text: "è", Gloss: "is"}, {Text: "e", Gloss: "and"}, {Text: "caffè", Gloss: "coffee"},
	}}}}
	e := guided.Exercise{Type: guided.Gap, Text: "Marco ___ qui.", Answers: []string{"è"}}

	expect(t, check(t, italian, e, guided.Answer{Text: "e"}), guided.NearMiss, guided.NoteAccent)
	e.StrictAccents = true
	expect(t, check(t, italian, e, guided.Answer{Text: "e"}), guided.Wrong, "")
	expect(t, check(t, italian, e, guided.Answer{Text: "è"}), guided.Correct, "")

	sentence := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "It is already nice.", Answers: []string{"Es ist schon schön."}}
	expect(t, check(t, german, sentence, guided.Answer{Text: "Es ist schon schoen"}), guided.Correct, "")
	expect(t, check(t, german, sentence, guided.Answer{Text: "Es ist schön schön"}), guided.NearMiss, guided.NoteAccent)
	expect(t, check(t, german, sentence, guided.Answer{Text: "Es ist schon schon"}), guided.Wrong, "")
	expect(t, check(t, german, sentence, guided.Answer{Text: "Es ist schon schöm"}), guided.NearMiss, guided.NoteTypo)
}

func TestNumbersMayBeTypedAsDigits(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "I drink three teas.", Answers: []string{"Ich trinke drei Tee."}}
	expect(t, check(t, german, e, guided.Answer{Text: "Ich trinke 3 Tee"}), guided.Correct, "")
	expect(t, check(t, german, e, guided.Answer{Text: "Ich trinke 4 Tee"}), guided.Wrong, "")

	back := guided.Exercise{Type: guided.Translate, From: "de", Prompt: "Ich trinke drei Tee.", Answers: []string{"I drink three [cups of |]tea."}}
	expect(t, check(t, german, back, guided.Answer{Text: "I drink 3 tea"}), guided.Correct, "")

	for _, pair := range [][2]string{
		{"twenty-two", "22"},
		{"one hundred and five", "105"},
		{"two thousand three hundred", "2300"},
		{"at nine fifteen", "at 9 15"},
		{"the one I want", "the 1 i want"},
		{"forty", "40"},
	} {
		e := guided.Exercise{Type: guided.Translate, From: "de", Prompt: "x", Answers: []string{pair[0]}}
		expect(t, check(t, german, e, guided.Answer{Text: pair[1]}), guided.Correct, "")
	}
}

func TestNumbersInSeveralWordsMayBeTypedAsOne(t *testing.T) {
	words := []guided.Word{}
	for text, n := range map[string]int{"dos": 2, "cinco": 5, "diez": 10, "veinte": 20, "treinta": 30, "ciento": 100, "mil": 1000} {
		words = append(words, guided.Word{Text: text, Gloss: "n", Number: number(n)})
	}
	spanish := guided.Course{ID: "es-en", Language: "es", From: "en", Units: []guided.Unit{{Words: words}}}
	for _, pair := range [][2]string{
		{"Tengo treinta y dos años.", "Tengo 32 años"},
		{"Cuesta ciento veinte euros.", "Cuesta 120 euros"},
		{"Son dos mil euros.", "Son 2000 euros"},
		{"Son las diez y cinco.", "Son las 10 y 5"},
		{"Son las diez y cinco.", "Son las diez y cinco"},
	} {
		e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "x", Answers: []string{pair[0]}}
		expect(t, check(t, spanish, e, guided.Answer{Text: pair[1]}), guided.Correct, "")
	}
	e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "x", Answers: []string{"Son las diez y cinco."}}
	expect(t, check(t, spanish, e, guided.Answer{Text: "Son las 15"}), guided.Wrong, "")
}

func TestItalianElisionsKeepTheirApostrophe(t *testing.T) {
	if guided.Key("un'", "it") == guided.Key("un", "it") {
		t.Error("un' and un have one key")
	}
	if got := guided.Key("'Ciao', dice. Un po'.", "it"); got != "ciao dice un po'" {
		t.Errorf("Key = %q", got)
	}
	if got := guided.Words("un' amica, l'acqua", "it"); !slices.Equal(got, []string{"un'", "amica", "l'acqua"}) {
		t.Errorf("Words = %q", got)
	}
	if guided.Key("un'", "es") != guided.Key("un", "es") {
		t.Error("only Italian keeps the apostrophe")
	}

	italian := guided.Course{ID: "it-en", Language: "it", From: "en", Units: []guided.Unit{{Words: []guided.Word{{Text: "un po'", Gloss: "a bit"}}}}}
	e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "a bit", Answers: []string{"un po'"}}
	expect(t, check(t, italian, e, guided.Answer{Text: "un po’"}), guided.Correct, "")
	expect(t, check(t, italian, e, guided.Answer{Text: "un po"}), guided.NearMiss, guided.NoteSpelling)

	choose := guided.Exercise{Type: guided.Gap, Text: "___ amica", Choices: []string{"un'", "un", "una"}, Answers: []string{"un'"}}
	expect(t, check(t, italian, choose, guided.Answer{Text: "un"}), guided.Wrong, "")
	expect(t, check(t, italian, choose, guided.Answer{Text: "un'"}), guided.Correct, "")
}

func TestTokensKnowWhereSentencesStart(t *testing.T) {
	var got []string
	for _, token := range guided.Tokens("Sie kommt. Kommen Sie?\nAna: Sie! ΤΑΞΙ", "de") {
		mark := token.Cased
		if token.Initial {
			mark = "^" + mark
		}
		got = append(got, mark)
	}
	if want := "^Sie kommt ^Kommen Sie ^Ana ^Sie ^ΤΑΞΙ"; strings.Join(got, " ") != want {
		t.Errorf("tokens = %q, want %q", strings.Join(got, " "), want)
	}
}
