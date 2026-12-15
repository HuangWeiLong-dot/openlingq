// Package robotstxt tells search engines which pages they may crawl: only the
// public ones, and none at all unless SEARCH_INDEXING is on.
package robotstxt

import (
	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/services"
)

// private are the pages that need an account, and the API.
var private = []string{
	"/dashboard", "/lessons", "/courses", "/vocabulary", "/review", "/lookup",
	"/settings", "/billing", "/exports", "/imports", "/onboarding", "/study-language",
	"/auth/", "/api/", "/mcp",
}

func Show(r *web.Request) *web.Response {
	if !services.From(r).SearchIndexing {
		return robots("User-agent: *\nDisallow: /\n")
	}

	body := "User-agent: *\nAllow: /\n"
	for _, path := range private {
		body += "Disallow: " + path + "\n"
	}
	body += "\nSitemap: " + config.From(r).App.URL + "/sitemap.xml\n"

	return robots(body)
}

func robots(body string) *web.Response {
	return web.Text(body).WithHeader("Content-Type", "text/plain; charset=utf-8")
}
