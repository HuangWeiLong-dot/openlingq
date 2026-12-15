// Package seo describes the public pages to search engines: the address of
// each page in every language, canonical links, robots rules and structured
// data. Public pages live at /pricing in English, /fr/pricing in French and
// /es/pricing in Spanish (i18n.Prefixed).
package seo

import (
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/i18n"
	"app/services"
)

const (
	repository = "https://github.com/alexisbcz/openlingq"
	discord    = "https://discord.gg/G7SZgjTDQr"
)

var ogLocales = map[i18n.Locale]string{i18n.English: "en_US", i18n.French: "fr_FR", i18n.Spanish: "es_ES"}

// Localize returns a public page's path in a language: "/pricing" is
// "/fr/pricing" in French, and the home page "/" is "/fr".
func Localize(locale i18n.Locale, path string) string {
	prefix := i18n.Prefix(locale)
	if prefix != "" && path == "/" {
		return prefix
	}

	return prefix + path
}

// Public is the middleware of the public pages. It links each page to its
// versions in the other languages, and shares the page's language prefix
// and those versions with the frontend, which builds its links with them.
// It runs after i18n.Prefixed.
type Public struct{}

func (Public) Handle(r *web.Request, next web.Next) *web.Response {
	locale := i18n.FromRequest(r)
	path := strings.TrimPrefix(r.URL.Path, i18n.PathPrefix(r))
	if path == "" {
		path = "/"
	}
	origin := config.From(r).App.URL

	alternates := map[i18n.Locale]string{}
	links := make([]head.Link, 0, len(i18n.Locales)+1)
	for _, l := range i18n.Locales {
		alternates[l] = Localize(l, path)
		links = append(links, head.Link{Rel: "alternate", Href: origin + alternates[l], Hreflang: string(l)})
	}
	links = append(links, head.Link{Rel: "alternate", Href: origin + path, Hreflang: "x-default"})

	head.Merge(r, head.Head{
		Canonical: head.CanonicalURL(origin + Localize(locale, path)),
		Links:     links,
		Meta:      map[string]string{"og:locale": ogLocales[locale]},
		Schemas:   Site(origin),
	})
	inertia.Share(r, "locale", locale)
	inertia.Share(r, "seo", map[string]any{"prefix": i18n.PathPrefix(r), "alternates": alternates})

	return next(r)
}

// Indexing keeps search engines away from every page unless SEARCH_INDEXING
// is on.
type Indexing struct{}

func (Indexing) Handle(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).SearchIndexing {
		head.Merge(r, head.Head{Robots: "noindex, nofollow"})
	}

	return next(r)
}

// Private hides pages that only make sense signed in, or that have nothing
// to find, from search engines.
var Private = head.Head{Robots: "noindex, follow"}

// Site describes OpenLingQ itself, on every page.
func Site(origin string) []head.Schema {
	return []head.Schema{
		jsonld.WebSite{Name: "OpenLingQ", URL: origin},
		jsonld.Organization{Name: "OpenLingQ", URL: origin, Logo: origin + "/icon-512.png", SameAs: []string{repository, discord}},
	}
}

// App describes the application, for the home page.
func App(origin, description string) head.Schema {
	return jsonld.Thing{
		"@type":               "SoftwareApplication",
		"name":                "OpenLingQ",
		"url":                 origin,
		"description":         description,
		"applicationCategory": "EducationalApplication",
		"operatingSystem":     "Web, iOS, Android",
		"isAccessibleForFree": true,
		"license":             "https://www.gnu.org/licenses/agpl-3.0.html",
		"image":               origin + "/og.png",
		"offers":              jsonld.Thing{"@type": "Offer", "price": "0", "priceCurrency": "USD"},
	}
}

// FAQ is a page's questions as structured data.
func FAQ(questions []i18n.Question) head.Schema {
	faq := make(jsonld.FAQ, len(questions))
	for i, q := range questions {
		faq[i] = jsonld.Question{Question: q.Question, Answer: q.Answer}
	}

	return faq
}

// Breadcrumbs is the trail from the home page to a public page, in the
// page's language. Each crumb is a name and a path.
func Breadcrumbs(r *web.Request, crumbs ...[2]string) head.Schema {
	origin := config.From(r).App.URL
	locale := i18n.FromRequest(r)

	trail := jsonld.Breadcrumbs{{Name: i18n.T(r).SEOHome, URL: origin + Localize(locale, "/")}}
	for _, crumb := range crumbs {
		trail = append(trail, jsonld.Breadcrumb{Name: crumb[0], URL: origin + Localize(locale, crumb[1])})
	}

	return trail
}
