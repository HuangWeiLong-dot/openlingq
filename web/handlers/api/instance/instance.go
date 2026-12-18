// Package instance describes this server to the apps before they sign in, so
// the app can check an address really is an OpenLingQ server.
package instance

import (
	"go.laravel.com/config"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/services"
	"app/speech"
	"app/support/languages"
)

type Instance struct {
	Name         string `json:"name"`
	Registration bool   `json:"registration"`
	// Providers are the sign-ins the apps can offer besides a password.
	Providers Providers            `json:"providers"`
	Languages []languages.Language `json:"languages"`
	// Desertant says whether the apps should run Desert Ant's on-device
	// models, and with which key.
	Desertant services.Desertant `json:"desertant"`
	// Speech says which languages the apps should speak with Gradium's
	// Phonon models on the device, and where to download each one's files.
	Speech speech.Offer `json:"speech"`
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
		Desertant:    services.From(r).Desertant,
		Speech: services.From(r).Phonon.Offer(config.From(r).App.StoragePath()).
			Absolute(func(path string) string { return urls.To(r, path) }),
	})
}
