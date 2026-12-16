// Package lookups looks a word up in the dictionary for the reader.
package lookups

import (
	"cmp"

	"go.laravel.com/web"

	"app/dictionary"
	"app/reading"
)

type Lookup struct {
	Language string `json:"language"`
	Word     string `json:"word"`
	// Lemma is the root form the user gave the word, when they gave one.
	Lemma string `json:"lemma"`
}

func Show(r *web.Request) *web.Response {
	query, err := r.Query[Lookup]()
	if err != nil {
		return web.Fail(err)
	}

	word := reading.Normalize(query.Word)
	if word == "" || query.Language == "" {
		return web.JSON(empty())
	}

	entry, err := dictionary.Lookup(r, query.Language, word)
	if err != nil {
		// The dictionary being down shouldn't stop the reader; it still
		// offers links to other dictionaries...
		return web.JSON(empty())
	}

	entry.LemmaDefinitions = []dictionary.Definition{}
	lemma := cmp.Or(reading.Normalize(query.Lemma), entry.Lemma)
	if lemma != "" && lemma != word {
		if root, err := dictionary.Lookup(r, query.Language, lemma); err == nil {
			entry.LemmaDefinitions = root.Definitions
		}
	}

	return web.JSON(entry)
}

func empty() dictionary.Entry {
	return dictionary.Entry{Definitions: []dictionary.Definition{}, LemmaDefinitions: []dictionary.Definition{}}
}
