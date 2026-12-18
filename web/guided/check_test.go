package guided_test

import (
	"slices"
	"testing"

	"app/guided"
)

var spanish = guided.Course{
	ID: "es-en", Language: "es", From: "en",
	Units: []guided.Unit{{Words: []guided.Word{
		{Text: "hablo", Gloss: "I speak"},
		{Text: "habla", Gloss: "he speaks"},
		{Text: "está", Gloss: "is"},
		{Text: "esta", Gloss: "this"},
		{Text: "gracias", Gloss: "thank you"},
		{Text: "español", Gloss: "Spanish"},
	}}},
}

func check(t *testing.T, course guided.Course, e guided.Exercise, answer guided.Answer) guided.Result {
	t.Helper()

	return guided.NewChecker(course).Check(e, answer)
}

func expect(t *testing.T, got guided.Result, verdict guided.Verdict, note string) {
	t.Helper()
	if got.Verdict != verdict || got.Note != note {
		t.Errorf("got %s (%q), want %s (%q); expected %q", got.Verdict, got.Note, verdict, note, got.Expected)
	}
}

func TestChooseTakesOnlyTheRightChoice(t *testing.T) {
	e := guided.Exercise{Type: guided.Choose, Prompt: "Hola", Choices: []string{"Hello", "Goodbye"}, Answer: "Hello"}

	expect(t, check(t, spanish, e, guided.Answer{Text: "Hello"}), guided.Correct, "")
	expect(t, check(t, spanish, e, guided.Answer{Text: "hello"}), guided.Correct, "")
	got := check(t, spanish, e, guided.Answer{Text: "Goodbye"})
	expect(t, got, guided.Wrong, "")
	if got.Expected != "Hello" {
		t.Errorf("expected = %q", got.Expected)
	}
}

func TestTranslateAcceptsEveryAlternative(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, From: "es", Prompt: "Me llamo Ana.", Answers: []string{"My name is Ana.", "I [am|'m] called Ana."}}

	for _, answer := range []string{"My name is Ana", "my name is ana!", "I am called Ana.", "I'm called Ana", "I’m called Ana", "  I am   called Ana "} {
		expect(t, check(t, spanish, e, guided.Answer{Text: answer}), guided.Correct, "")
	}
	expect(t, check(t, spanish, e, guided.Answer{Text: "Her name is Ana"}), guided.Wrong, "")
}

func TestEnglishContractionsMatchTheirLongForms(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, From: "es", Prompt: "No estoy bien.", Answers: []string{"I am not well."}}

	expect(t, check(t, spanish, e, guided.Answer{Text: "I'm not well"}), guided.Correct, "")
	e.Answers = []string{"I'm not well."}
	expect(t, check(t, spanish, e, guided.Answer{Text: "I am not well"}), guided.Correct, "")
}

func TestMissingAccentsAreANearMiss(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "I speak Spanish.", Answers: []string{"Hablo español."}}

	got := check(t, spanish, e, guided.Answer{Text: "hablo espanol"})
	expect(t, got, guided.NearMiss, guided.NoteAccent)
	if got.Expected != "Hablo español." {
		t.Errorf("expected = %q", got.Expected)
	}
}

func TestSmallTyposAreANearMiss(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "Thank you.", Answers: []string{"Gracias."}}

	expect(t, check(t, spanish, e, guided.Answer{Text: "Garcias"}), guided.NearMiss, guided.NoteTypo)
	expect(t, check(t, spanish, e, guided.Answer{Text: "Gracia"}), guided.NearMiss, guided.NoteTypo)
	expect(t, check(t, spanish, e, guided.Answer{Text: "Grcas"}), guided.Wrong, "")
}

func TestATypoThatSpellsAnotherWordIsWrong(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "I speak.", Answers: []string{"Hablo."}}

	expect(t, check(t, spanish, e, guided.Answer{Text: "Habla"}), guided.Wrong, "")
	expect(t, check(t, spanish, e, guided.Answer{Text: "Hablp"}), guided.NearMiss, guided.NoteTypo)
}

func TestShortWordsMustBeExact(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, From: "es", Prompt: "Sí.", Answers: []string{"Yes."}}

	expect(t, check(t, spanish, e, guided.Answer{Text: "Yed"}), guided.Wrong, "")
}

func TestOnlyOneWordMayHaveATypo(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, From: "es", Prompt: "…", Answers: []string{"Good morning friend"}}

	expect(t, check(t, spanish, e, guided.Answer{Text: "Good mornign friend"}), guided.NearMiss, guided.NoteTypo)
	expect(t, check(t, spanish, e, guided.Answer{Text: "Goud mornign friend"}), guided.Wrong, "")
	expect(t, check(t, spanish, e, guided.Answer{Text: "Good morningfriend"}), guided.NearMiss, guided.NoteTypo)
}

func TestBuildIgnoresPunctuationButNotTypos(t *testing.T) {
	e := guided.Exercise{Type: guided.Build, From: "en", Prompt: "Hello, good morning.", Answer: "Hola, buenos días.", Answers: []string{"Buenos días, hola."}}

	expect(t, check(t, spanish, e, guided.Answer{Text: "Hola buenos días"}), guided.Correct, "")
	expect(t, check(t, spanish, e, guided.Answer{Text: "buenos días hola"}), guided.Correct, "")
	expect(t, check(t, spanish, e, guided.Answer{Text: "Hola buenas días"}), guided.Wrong, "")
}

func TestMatchNeedsEveryPairAndCountsWrongTaps(t *testing.T) {
	pairs := [][2]string{{"hola", "hello"}, {"adiós", "goodbye"}, {"gracias", "thank you"}}
	e := guided.Exercise{Type: guided.Match, Pairs: pairs}

	expect(t, check(t, spanish, e, guided.Answer{Pairs: pairs}), guided.Correct, "")
	expect(t, check(t, spanish, e, guided.Answer{Pairs: pairs, Mistakes: 2}), guided.NearMiss, guided.NoteMatch)
	swapped := [][2]string{{"hola", "goodbye"}, {"adiós", "hello"}, {"gracias", "thank you"}}
	expect(t, check(t, spanish, e, guided.Answer{Pairs: swapped}), guided.Wrong, "")
	expect(t, check(t, spanish, e, guided.Answer{Pairs: pairs[:2]}), guided.Wrong, "")
}

func TestGapWithChoicesOrTyped(t *testing.T) {
	picked := guided.Exercise{Type: guided.Gap, Text: "Buenas ___.", Choices: []string{"noches", "días"}, Answers: []string{"noches"}}
	expect(t, check(t, spanish, picked, guided.Answer{Text: "noches"}), guided.Correct, "")
	expect(t, check(t, spanish, picked, guided.Answer{Text: "días"}), guided.Wrong, "")

	typed := guided.Exercise{Type: guided.Gap, Text: "¿Cómo ___?", Answers: []string{"estás", "está"}}
	expect(t, check(t, spanish, typed, guided.Answer{Text: "estás"}), guided.Correct, "")
	expect(t, check(t, spanish, typed, guided.Answer{Text: "esta"}), guided.NearMiss, guided.NoteAccent)
}

func TestListenPickOrType(t *testing.T) {
	picked := guided.Exercise{Type: guided.Listen, Mode: guided.Pick, Text: "Buenos días.", Choices: []string{"Buenos días.", "Buenas noches."}}
	expect(t, check(t, spanish, picked, guided.Answer{Text: "Buenos días."}), guided.Correct, "")
	expect(t, check(t, spanish, picked, guided.Answer{Text: "Buenas noches."}), guided.Wrong, "")

	typed := guided.Exercise{Type: guided.Listen, Mode: guided.Type, Text: "Más o menos.", Answers: []string{"Mas o menos"}}
	expect(t, check(t, spanish, typed, guided.Answer{Text: "más o menos"}), guided.Correct, "")
	expect(t, check(t, spanish, typed, guided.Answer{Text: "Mas o menso"}), guided.NearMiss, guided.NoteTypo)
	expect(t, check(t, spanish, typed, guided.Answer{Skipped: true}), guided.Skipped, "")
}

func TestSpeakingAcceptsAMisheardWord(t *testing.T) {
	e := guided.Exercise{Type: guided.Speak, Text: "Hola, me llamo Ana. Mucho gusto."}

	expect(t, check(t, spanish, e, guided.Answer{Text: "hola me llamo ana mucho gusto"}), guided.Correct, "")
	expect(t, check(t, spanish, e, guided.Answer{Text: "hola me llamo Anna mucho gusto"}), guided.NearMiss, guided.NoteSpeech)
	expect(t, check(t, spanish, e, guided.Answer{Text: "buenas noches"}), guided.Wrong, "")
	expect(t, check(t, spanish, e, guided.Answer{Skipped: true}), guided.Skipped, "")
}

func TestOnlyListeningAndSpeakingCanBeSkipped(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, From: "es", Prompt: "Hola.", Answers: []string{"Hello."}}

	expect(t, check(t, spanish, e, guided.Answer{Skipped: true}), guided.Wrong, "")
}

func TestRussianIgnoresStressMarksAndYo(t *testing.T) {
	russian := guided.Course{Language: "ru", From: "en"}
	e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "Everything is fine.", Answers: []string{"Всё хорошо́."}}

	expect(t, check(t, russian, e, guided.Answer{Text: "Все хорошо"}), guided.Correct, "")
	expect(t, check(t, russian, e, guided.Answer{Text: "всё хорошо"}), guided.Correct, "")
}

func TestUkrainianApostrophesAreAllTheSame(t *testing.T) {
	ukrainian := guided.Course{Language: "uk", From: "en"}
	e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "Name", Answers: []string{"Ім’я"}}

	for _, answer := range []string{"ім'я", "Імʼя", "ім`я"} {
		expect(t, check(t, ukrainian, e, guided.Answer{Text: answer}), guided.Correct, "")
	}
	expect(t, check(t, ukrainian, e, guided.Answer{Text: "имя"}), guided.Wrong, "")
}

func TestGermanTakesUmlautsSpelledOut(t *testing.T) {
	german := guided.Course{Language: "de", From: "en", Units: []guided.Unit{{Words: []guided.Word{{Text: "schon", Gloss: "already"}}}}}
	e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "nice; the street", Answers: []string{"schön, Straße"}}

	expect(t, check(t, german, e, guided.Answer{Text: "schoen, strasse"}), guided.Correct, "")
	expect(t, check(t, german, e, guided.Answer{Text: "schon, Straße"}), guided.NearMiss, guided.NoteAccent)
}

func TestExpandWritesOutChoices(t *testing.T) {
	got, err := guided.Expand("[Hi|Hello], [the |]house")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Hi, the house", "Hi, house", "Hello, the house", "Hello, house"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}

	for _, bad := range []string{"[a|b", "a]b", "[a[b]]"} {
		if _, err := guided.Expand(bad); err == nil {
			t.Errorf("Expand(%q) has no error", bad)
		}
	}
}

func TestWordsKeepElisionsAndSplitHyphens(t *testing.T) {
	got := guided.Words("L'acqua è fredda, dell’amico! Что-то 3 раза.", "it")
	want := []string{"l'acqua", "è", "fredda", "dell'amico", "что", "то", "раза"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestViewsHideTheAnswersAndKeepTheirOrder(t *testing.T) {
	glossary := spanish.Glossary()
	e := guided.Exercise{ID: "b", Type: guided.Build, From: "en", Prompt: "Thank you.", Answer: "¡Gracias, español!", Distractors: []string{"hablo"}}

	a := guided.NewView(spanish, glossary, nil, e, 7)
	b := guided.NewView(spanish, glossary, nil, e, 7)
	if !slices.Equal(a.Tiles, b.Tiles) {
		t.Errorf("the same seed shuffled differently: %q, %q", a.Tiles, b.Tiles)
	}
	tiles := slices.Clone(a.Tiles)
	slices.Sort(tiles)
	if want := []string{"Gracias", "español", "hablo"}; !slices.Equal(tiles, want) {
		t.Errorf("tiles = %q, want %q", tiles, want)
	}
	if len(a.Words) != 0 {
		t.Errorf("an exercise answered in Spanish shows glosses: %v", a.Words)
	}

	shown := guided.NewView(spanish, glossary, map[string]bool{"hablo": true}, guided.Exercise{Type: guided.Translate, From: "es", Prompt: "Hablo español.", Answers: []string{"I speak Spanish."}}, 1)
	if len(shown.Words) != 2 || shown.Words[0].Text != "hablo" || !shown.Words[0].New || shown.Words[1].New {
		t.Errorf("words = %+v", shown.Words)
	}
}

func TestDrawTestSpreadsOverLessons(t *testing.T) {
	pools := [][]int{{1, 2, 3, 4, 5, 6, 7, 8}, {11, 12, 13, 14, 15, 16, 17, 18}, {21, 22}}

	drawn := guided.DrawTest(pools, 3)
	if len(drawn) != guided.TestSize {
		t.Fatalf("drew %d", len(drawn))
	}
	counts := map[int]int{}
	for _, n := range drawn {
		counts[n/10]++
	}
	if counts[0] != 5 || counts[1] != 5 || counts[2] != 2 {
		t.Errorf("counts = %v", counts)
	}
}
