package i18n

import (
	"reflect"
	"testing"

	"app/guided"
)

// The guided courses translate their texts into the interface languages.
func TestTheCoursesKnowTheInterfaceLanguages(t *testing.T) {
	var locales []string
	for _, locale := range Locales {
		locales = append(locales, string(locale))
	}
	if !reflect.DeepEqual(locales, guided.Locales) {
		t.Errorf("guided.Locales = %v, want %v", guided.Locales, locales)
	}
}

func TestEveryLanguageHasEveryMessage(t *testing.T) {
	for _, locale := range Locales {
		messages, ok := dictionaries[locale]
		if !ok {
			t.Fatalf("%s has no dictionary", locale)
		}
		value := reflect.ValueOf(*messages)
		for i := range value.NumField() {
			if value.Field(i).String() == "" {
				t.Errorf("%s is missing %s", locale, value.Type().Field(i).Name)
			}
		}
	}
}

func TestNegotiate(t *testing.T) {
	cases := map[string]Locale{
		"":                        English,
		"fr-FR,fr;q=0.9,en;q=0.8": French,
		"de-DE,de;q=0.9,es;q=0.5": Spanish,
		"en;q=0.4, fr-CA;q=0.7":   French,
		"de,it":                   English,
		"es;q=abc, fr;q=0.2":      French,
		"ES-mx":                   Spanish,
		"fr;q=0":                  English,
	}
	for header, want := range cases {
		if got := Negotiate(header); got != want {
			t.Errorf("Negotiate(%q) = %s, want %s", header, got, want)
		}
	}
}
