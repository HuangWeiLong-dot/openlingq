// Package docsearch serves the documentation's search index, which the search
// dialog loads when it first opens and searches in the browser.
package docsearch

import (
	"go.laravel.com/web"

	"app/i18n"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	site, err := services.From(r).Docs.Site()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(site.Search(i18n.FromRequest(r)))
}
