// Package sitemaps lists the public pages for search engines, each with its
// address in every language.
package sitemaps

import (
	"encoding/xml"
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/handlers/learnpages"
	"app/i18n"
	"app/seo"
	"app/services"
	"app/support/languages"
)

type urlset struct {
	XMLName xml.Name `xml:"urlset"`
	XMLNS   string   `xml:"xmlns,attr"`
	XHTML   string   `xml:"xmlns:xhtml,attr"`
	URLs    []entry  `xml:"url"`
}

type entry struct {
	Loc        string      `xml:"loc"`
	Alternates []alternate `xml:"xhtml:link"`
}

type alternate struct {
	Rel      string `xml:"rel,attr"`
	Hreflang string `xml:"hreflang,attr"`
	Href     string `xml:"href,attr"`
}

func Show(r *web.Request) *web.Response {
	if !services.From(r).SearchIndexing {
		return web.Abort(http.StatusNotFound)
	}

	site, err := services.From(r).Docs.Site()
	if err != nil {
		return web.Fail(err)
	}

	paths := []string{"/", "/pricing", "/learn"}
	for _, l := range languages.All {
		paths = append(paths, "/learn/"+learnpages.Slug(l))
	}
	for _, page := range site.Pages(i18n.Default) {
		paths = append(paths, page.URL())
	}

	origin := config.From(r).App.URL
	set := urlset{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9", XHTML: "http://www.w3.org/1999/xhtml"}
	for _, path := range paths {
		alternates := make([]alternate, 0, len(i18n.Locales)+1)
		for _, locale := range i18n.Locales {
			alternates = append(alternates, alternate{Rel: "alternate", Hreflang: string(locale), Href: origin + seo.Localize(locale, path)})
		}
		alternates = append(alternates, alternate{Rel: "alternate", Hreflang: "x-default", Href: origin + path})

		for _, locale := range i18n.Locales {
			set.URLs = append(set.URLs, entry{Loc: origin + seo.Localize(locale, path), Alternates: alternates})
		}
	}

	body, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(xml.Header+string(body)).WithHeader("Content-Type", "application/xml; charset=utf-8")
}
