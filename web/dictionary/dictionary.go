// Package dictionary looks words up in Wiktionary.
package dictionary

import (
	"context"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/httpclient"

	"app/importers"
	"app/services"
)

type Entry struct {
	Definitions []Definition `json:"definitions"`
	// Lemma is the dictionary form, when the word is an inflected form of
	// another (fue → ser).
	Lemma string `json:"lemma"`
	// LemmaDefinitions define the lemma, since an inflected form's own
	// definitions only say which form it is ("third-person singular of …").
	LemmaDefinitions []Definition `json:"lemma_definitions"`
}

type Definition struct {
	PartOfSpeech string `json:"part_of_speech"`
	Text         string `json:"text"`
}

var (
	formOf = regexp.MustCompile(`form-of-definition-link[^>]*>(?:<[^>]+>)*<a([^>]*)>([^<]+)</a>`)
	// The link's title is the entry's page name, which drops the stress
	// marks and macrons its text shows (разгова́ривать → разговаривать).
	title = regexp.MustCompile(`title="([^"#]+)`)
	tags  = regexp.MustCompile(`<[^>]*>`)
)

// Lookup returns the English definitions of a word in a language. A word the
// dictionary doesn't have returns an empty entry, not an error.
func Lookup(ctx context.Context, language, word string) (Entry, error) {
	// v2: lemmas lost their stress marks.
	key := "dictionary:v2:" + language + ":" + word

	return cache.Remember(ctx, key, 30*24*time.Hour, func(ctx context.Context) (Entry, error) {
		for _, candidate := range uniq(word, strings.ToLower(word)) {
			entry, found, err := fetch(ctx, language, candidate)
			if err != nil || found {
				return entry, err
			}
		}

		return Entry{Definitions: []Definition{}}, nil
	})
}

type section struct {
	PartOfSpeech string `json:"partOfSpeech"`
	Definitions  []struct {
		Definition string `json:"definition"`
	} `json:"definitions"`
}

func fetch(ctx context.Context, language, word string) (Entry, bool, error) {
	endpoint := strings.TrimRight(services.From(ctx).DictionaryURL, "/") + "/page/definition/" + url.PathEscape(word)

	res, err := httpclient.Header("User-Agent", importers.UserAgent).AcceptJSON().Get(ctx, endpoint)
	if err != nil {
		return Entry{}, false, err
	}
	if res.Status == http.StatusNotFound {
		return Entry{}, false, nil
	}
	if err := res.EnsureSuccessful(); err != nil {
		return Entry{}, false, err
	}

	languages, err := res.JSON[map[string][]section]()
	if err != nil {
		return Entry{}, false, err
	}

	sections, ok := languages[language]
	if !ok {
		return Entry{}, false, nil
	}

	entry := Entry{Definitions: []Definition{}}
	for _, s := range sections {
		for _, d := range s.Definitions {
			if entry.Lemma == "" {
				if m := formOf.FindStringSubmatch(d.Definition); m != nil {
					entry.Lemma = html.UnescapeString(m[2])
					if t := title.FindStringSubmatch(m[1]); t != nil {
						entry.Lemma = html.UnescapeString(t[1])
					}
				}
			}
			if text := plain(d.Definition); text != "" {
				entry.Definitions = append(entry.Definitions, Definition{PartOfSpeech: s.PartOfSpeech, Text: text})
			}
		}
	}

	return entry, len(entry.Definitions) > 0, nil
}

func plain(definition string) string {
	return strings.Join(strings.Fields(html.UnescapeString(tags.ReplaceAllString(definition, ""))), " ")
}

func uniq(values ...string) []string {
	var out []string
	for _, v := range values {
		if v != "" && (len(out) == 0 || out[len(out)-1] != v) {
			out = append(out, v)
		}
	}

	return out
}
