// Package llmsfull serves /llms-full.txt: every page of the documentation as
// Markdown, in one file, for AI agents.
package llmsfull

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

	return web.Text(site.Full(config.From(r).App.URL))
}
