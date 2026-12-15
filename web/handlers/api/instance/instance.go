// Package instance describes this server to the apps before they sign in, so
// the app can check an address really is an OpenLingQ server.
package instance

import (
	"go.laravel.com/web"

	"app/services"
	"app/support/languages"
)

type Instance struct {
	Name         string               `json:"name"`
	Registration bool                 `json:"registration"`
	Languages    []languages.Language `json:"languages"`
}

func Show(r *web.Request) *web.Response {
	return web.JSON(Instance{
		Name:         "OpenLingQ",
		Registration: services.From(r).Registration,
		Languages:    languages.All,
	})
}
