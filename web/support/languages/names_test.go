package languages

import "testing"

func TestEveryLanguageHasAFrenchAndSpanishName(t *testing.T) {
	for _, locale := range []string{"fr", "es"} {
		for _, language := range All {
			if _, ok := names[locale][language.Code]; !ok {
				t.Errorf("%s has no %s name", language.Code, locale)
			}
		}
	}
}

func TestALanguageNameAsATitleHasNoArticle(t *testing.T) {
	cases := []struct{ code, locale, want string }{
		{"de", "fr", "Allemand"},
		{"ru", "fr", "Russe"},
		{"la", "fr", "Latin"},
		{"el", "es", "Griego"},
		{"uk", "es", "Ucraniano"},
		{"it", "en", "Italian"},
	}
	for _, c := range cases {
		language, _ := Find(c.code)
		if got := language.TitleIn(c.locale); got != c.want {
			t.Errorf("%s in %s: got %q, want %q", c.code, c.locale, got, c.want)
		}
	}
}
