// Package speechfiles serves the Phonon models and voices that
// speech:download keeps on this server, to the browser and the apps.
package speechfiles

import (
	"net/http"
	"path/filepath"
	"slices"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/services"
	"app/speech"
)

func Show(r *web.Request) *web.Response {
	settings := services.From(r).Phonon
	language, file := r.PathValue("language"), r.PathValue("file")
	if !settings.Allowed(language) || !slices.Contains(speech.Files, file) {
		return web.Abort(http.StatusNotFound)
	}

	// A file asked for at its model's revision never changes; another one may.
	cache := "no-cache"
	if r.URL.Query().Get("rev") == speech.Short(speech.Models[language].Revision) {
		cache = "public, max-age=31536000, immutable"
	}

	return web.File(filepath.Join(settings.Folder(config.From(r).App.StoragePath(), language), file)).
		WithHeader("Cache-Control", cache).
		WithHeader("Access-Control-Allow-Origin", "*").
		WithHeader("Cross-Origin-Resource-Policy", "cross-origin")
}
