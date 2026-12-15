// Package instance describes this server to the apps before they sign in, so
// the app can check an address really is an OpenLingQ server.
package instance

import (
	"go.laravel.com/web"

	"app/services"
	"app/support/languages"
)

type Instance struct {
	Name         string `json:"name"`
	Registration bool   `json:"registration"`
	// Providers are the sign-ins the apps can offer besides a password.
	Providers Providers            `json:"providers"`
	Languages []languages.Language `json:"languages"`
}

type Providers struct {
	Google bool `json:"google"`
}

func Show(r *web.Request) *web.Response {
	return web.JSON(Instance{
		Name:         "OpenLingQ",
		Registration: services.From(r).Registration,
		Providers:    Providers{Google: services.From(r).GoogleEnabled},
		Languages:    languages.All,
	})
}
