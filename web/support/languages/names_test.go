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
