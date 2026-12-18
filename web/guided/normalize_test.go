package guided_test

import (
	"testing"

	"app/guided"
)

func TestLatinIgnoresMacronsAndBreves(t *testing.T) {
	for _, pair := range [][2]string{
		{"Rosā", "rosa"},
		{"ā ē ī ō ū ȳ", "a e i o u y"},
		{"Ā Ē Ī Ō Ū Ȳ", "a e i o u y"},
		{"puellă", "puella"},
		{"Rōma est in Ītaliā.", "roma est in italia"},
	} {
		if got, want := guided.Key(pair[0], "la"), guided.Key(pair[1], "la"); got != want {
			t.Errorf("Key(%q) = %q, Key(%q) = %q", pair[0], got, pair[1], want)
		}
	}
}

func TestLatinTreatsJAsIAndVAsU(t *testing.T) {
	for _, pair := range [][2]string{
		{"Iūlia", "Julia"},
		{"vīnum", "uinum"},
		{"Iuppiter", "Juppiter"},
		{"VENI VIDI VICI", "ueni uidi uici"},
		{"cuius", "cujus"},
	} {
		if got, want := guided.Key(pair[0], "la"), guided.Key(pair[1], "la"); got != want {
			t.Errorf("Key(%q) = %q, Key(%q) = %q", pair[0], got, pair[1], want)
		}
	}
}

func TestOnlyLatinFoldsMacronsAndLetters(t *testing.T) {
	if guided.Key("vino", "it") == guided.Key("uino", "it") {
		t.Error("Italian v matches u")
	}
	if guided.Key("jam", "en") == guided.Key("iam", "en") {
		t.Error("English j matches i")
	}
	if guided.Key("ā", "es") == guided.Key("a", "es") {
		t.Error("a macron is dropped outside Latin")
	}
}

func TestLatinAnswersPassWithOrWithoutMacrons(t *testing.T) {
	latin := guided.Course{Language: "la", From: "en", Units: []guided.Unit{{Words: []guided.Word{{Text: "vīnum", Gloss: "wine"}}}}}
	e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "Julia drinks wine.", Answers: []string{"Iūlia vīnum bibit."}}

	for _, answer := range []string{"Iūlia vīnum bibit.", "Iulia vinum bibit", "Julia vinum bibit", "iulia uinum bibit", "JULIA VĪNUM BIBIT"} {
		expect(t, check(t, latin, e, guided.Answer{Text: answer}), guided.Correct, "")
	}
	expect(t, check(t, latin, e, guided.Answer{Text: "Iulia vinum bibet"}), guided.NearMiss, guided.NoteTypo)
	expect(t, check(t, latin, e, guided.Answer{Text: "Iulia aquam bibit"}), guided.Wrong, "")
}
