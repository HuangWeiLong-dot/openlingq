// Package languages lists the languages people can study.
package languages

import "slices"

type Language struct {
	Code string `json:"code"`
	Name string `json:"name"`
	// Spaceless languages don't separate words with spaces, so the reader
	// splits them with a dictionary-based segmenter...
	Spaceless bool `json:"spaceless"`
	RTL       bool `json:"rtl"`
}

var All = []Language{
	{Code: "ar", Name: "Arabic", RTL: true},
	{Code: "zh", Name: "Chinese", Spaceless: true},
	{Code: "cs", Name: "Czech"},
	{Code: "da", Name: "Danish"},
	{Code: "nl", Name: "Dutch"},
	{Code: "en", Name: "English"},
	{Code: "fi", Name: "Finnish"},
	{Code: "fr", Name: "French"},
	{Code: "de", Name: "German"},
	{Code: "el", Name: "Greek"},
	{Code: "he", Name: "Hebrew", RTL: true},
	{Code: "hi", Name: "Hindi"},
	{Code: "id", Name: "Indonesian"},
	{Code: "it", Name: "Italian"},
	{Code: "ja", Name: "Japanese", Spaceless: true},
	{Code: "ko", Name: "Korean"},
	{Code: "la", Name: "Latin"},
	{Code: "no", Name: "Norwegian"},
	{Code: "pl", Name: "Polish"},
	{Code: "pt", Name: "Portuguese"},
	{Code: "ro", Name: "Romanian"},
	{Code: "ru", Name: "Russian"},
	{Code: "es", Name: "Spanish"},
	{Code: "sv", Name: "Swedish"},
	{Code: "th", Name: "Thai", Spaceless: true},
	{Code: "tr", Name: "Turkish"},
	{Code: "uk", Name: "Ukrainian"},
	{Code: "vi", Name: "Vietnamese"},
}

func Codes() []string {
	codes := make([]string, len(All))
	for i, language := range All {
		codes[i] = language.Code
	}

	return codes
}

func Find(code string) (Language, bool) {
	i := slices.IndexFunc(All, func(l Language) bool { return l.Code == code })
	if i < 0 {
		return Language{}, false
	}

	return All[i], true
}
