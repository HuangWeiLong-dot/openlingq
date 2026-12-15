// Package lookups looks a word up in the dictionary for the reader.
package lookups

import (
	"go.laravel.com/web"

	"app/dictionary"
	"app/reading"
)

type Lookup struct {
	Language string `json:"language"`
	Word     string `json:"word"`
}

func Show(r *web.Request) *web.Response {
	query, err := r.Query[Lookup]()
	if err != nil {
		return web.Fail(err)
	}

	word := reading.Normalize(query.Word)
	if word == "" || query.Language == "" {
		return web.JSON(dictionary.Entry{Definitions: []dictionary.Definition{}})
	}

	entry, err := dictionary.Lookup(r, query.Language, word)
	if err != nil {
		// The dictionary being down shouldn't stop the reader; it still
		// offers links to other dictionaries...
		return web.JSON(dictionary.Entry{Definitions: []dictionary.Definition{}})
	}

	return web.JSON(entry)
}
