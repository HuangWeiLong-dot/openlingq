// Package learnpages are the public pages about learning each language, such
// as /learn/japanese, that people find when they search for a way to learn it.
package learnpages

import (
	"net/http"
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/i18n"
	"app/seo"
	"app/support/languages"
)

type language struct {
	Code      string `json:"code"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	Spaceless bool   `json:"spaceless"`
	RTL       bool   `json:"rtl"`
}

// Index lists every language there is a page for.
func Index(r *web.Request) *web.Response {
	t := i18n.T(r)
	title := strings.ReplaceAll(t.SEOLearnTitle, ":language", t.SEOLanguages)

	head.Merge(r, head.Head{
		Title:       title,
		Description: t.SEOLanguagesDescription,
		Schemas:     []head.Schema{seo.Breadcrumbs(r, [2]string{title, "/learn"})},
	})

	return inertia.Render("Learn/Index", inertia.Props{"languages": all(i18n.FromRequest(r))})
}

func Show(r *web.Request) *web.Response {
	locale := i18n.FromRequest(r)
	found, ok := find(r.PathValue("language"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	t := i18n.T(r)
	name := found.NameIn(string(locale))
	title := strings.ReplaceAll(t.SEOLearnTitle, ":language", name)
	faq := i18n.LearnFAQ(locale, name)

	head.Merge(r, head.Head{
		Title:       title,
		Description: strings.ReplaceAll(t.SEOLearnDescription, ":language", name),
		Schemas: []head.Schema{
			seo.Breadcrumbs(r, [2]string{strings.ReplaceAll(t.SEOLearnTitle, ":language", t.SEOLanguages), "/learn"}, [2]string{title, "/learn/" + Slug(found)}),
			seo.FAQ(faq),
		},
	})

	return inertia.Render("Learn/Show", inertia.Props{
		"language":  view(found, locale),
		"languages": all(locale),
		"faq":       faq,
	})
}

// Slug is the language's address under /learn: its English name, lowercased.
func Slug(l languages.Language) string {
	return strings.ToLower(l.Name)
}

func find(slug string) (languages.Language, bool) {
	for _, l := range languages.All {
		if Slug(l) == slug {
			return l, true
		}
	}

	return languages.Language{}, false
}

func all(locale i18n.Locale) []language {
	views := make([]language, len(languages.All))
	for i, l := range languages.All {
		views[i] = view(l, locale)
	}

	return views
}

func view(l languages.Language, locale i18n.Locale) language {
	return language{Code: l.Code, Slug: Slug(l), Name: l.NameIn(string(locale)), Spaceless: l.Spaceless, RTL: l.RTL}
}
