// Package llmstxt serves /llms.txt (https://llmstxt.org), the documentation's
// index for AI agents, linking the Markdown of every page.
package llmstxt

import (
	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/services"
)

func Show(r *web.Request) *web.Response {
	site, err := services.From(r).Docs.Site()
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(site.Index(config.From(r).App.URL))
}
