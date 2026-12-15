package i18n

import "testing"

func TestEveryLanguageAnswersTheSameQuestions(t *testing.T) {
	for _, locale := range Locales {
		if len(homeFAQ[locale]) != len(homeFAQ[Default]) || len(learnFAQ[locale]) != len(learnFAQ[Default]) {
			t.Errorf("%s doesn't answer the same questions as English", locale)
		}
	}
}
