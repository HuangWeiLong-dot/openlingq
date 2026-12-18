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

var greek = guided.Course{
	ID: "el-en", Language: "el", From: "en",
	Units: []guided.Unit{{Words: []guided.Word{
		{Text: "καλός", Gloss: "good"},
		{Text: "πόσο", Gloss: "how much"},
		{Text: "πού", Gloss: "where"},
		{Text: "που", Gloss: "that; which"},
		{Text: "Ελλάδα", Gloss: "Greece"},
		{Text: "προϊόν", Gloss: "product"},
	}}},
}

func TestGreekCapitalSigmaEndsAWordAsFinalSigma(t *testing.T) {
	for _, pair := range [][2]string{
		{"ΚΑΛΟΣ", "καλος"},
		{"ΚΑΛΌΣ ΦΊΛΟΣ!", "καλός φίλος"},
		{"Σοφία", "σοφία"},
		{"ΣΑΣ", "σας"},
	} {
		if got := guided.Key(pair[0], "el"); got != pair[1] {
			t.Errorf("Key(%q) = %q, want %q", pair[0], got, pair[1])
		}
	}
}

func TestGreekKeepsItsTonosAndDieresisInTheKey(t *testing.T) {
	if guided.Key("πού", "el") == guided.Key("που", "el") {
		t.Error("the tonos is dropped from the key")
	}
	if guided.Key("ρολόι", "el") == guided.Key("ρολοί", "el") {
		t.Error("the dieresis is dropped from the key")
	}
	if got := guided.Key("καλημέρα;", "el"); got != "καλημέρα" {
		t.Errorf("the Greek question mark is kept: %q", got)
	}
}

func TestGreekBareDropsTonosDieresisAndFinalSigma(t *testing.T) {
	for _, pair := range [][2]string{
		{"καλός", "καλοσ"},
		{"Ελλάδα", "ελλαδα"},
		{"προϊόν", "προιον"},
		{"ΐ ΰ", "ι υ"},
		{"σας", "σασ"},
	} {
		if got := guided.Bare(guided.Key(pair[0], "el"), "el"); got != pair[1] {
			t.Errorf("Bare(%q) = %q, want %q", pair[0], got, pair[1])
		}
	}
}

func TestGreekAnswersPassWithoutTonosOrWithAPlainSigma(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "Good product, Greece.", Answers: []string{"Καλός προϊόν, Ελλάδα."}}

	expect(t, check(t, greek, e, guided.Answer{Text: "καλός προϊόν, Ελλάδα"}), guided.Correct, "")
	expect(t, check(t, greek, e, guided.Answer{Text: "ΚΑΛΟΣ ΠΡΟΪΟΝ ΕΛΛΑΔΑ"}), guided.NearMiss, guided.NoteAccent)
	for _, answer := range []string{"καλος προιον ελλαδα", "καλός προιόν Ελλάδα", "καλός προίον Ελλάδα"} {
		got := check(t, greek, e, guided.Answer{Text: answer})
		expect(t, got, guided.NearMiss, guided.NoteAccent)
		if got.Expected != "Καλός προϊόν, Ελλάδα." {
			t.Errorf("%q: expected = %q", answer, got.Expected)
		}
	}
	// A σ for the final ς is a slip of spelling, not of accents.
	for _, answer := range []string{"καλόσ προϊόν Ελλάδα", "καλοσ προιον ελλαδα"} {
		expect(t, check(t, greek, e, guided.Answer{Text: answer}), guided.NearMiss, guided.NoteSpelling)
	}
	expect(t, check(t, greek, e, guided.Answer{Text: "καλή προϊόν Ελλάδα"}), guided.Wrong, "")
}

func TestGreekTyposStillCount(t *testing.T) {
	e := guided.Exercise{Type: guided.Translate, From: "en", Prompt: "Greece", Answers: []string{"Ελλάδα"}}

	expect(t, check(t, greek, e, guided.Answer{Text: "Ελάδα"}), guided.NearMiss, guided.NoteTypo)
	expect(t, check(t, greek, e, guided.Answer{Text: "Ελαδα"}), guided.NearMiss, guided.NoteTypo)

	where := guided.Exercise{Type: guided.Gap, Text: "___ είσαι;", Answers: []string{"Πού"}}
	expect(t, check(t, greek, where, guided.Answer{Text: "πού"}), guided.Correct, "")
	expect(t, check(t, greek, where, guided.Answer{Text: "που"}), guided.NearMiss, guided.NoteAccent)
}
