// Package speechbundles serves the Core ML bundles of Phonon that iOS runs:
// a bundle.json and the files it lists, kept on this server by
// speech:download or exported by the operator.
package speechbundles

import (
	"net/http"
	"path/filepath"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/services"
	"app/speech"
)

func Show(r *web.Request) *web.Response {
	settings := services.From(r).Phonon
	language, file := r.PathValue("language"), r.PathValue("path")
	if !settings.Allowed(language) {
		return web.Abort(http.StatusNotFound)
	}
	dir := filepath.Join(settings.Folder(config.From(r).App.StoragePath(), language), speech.CoreMLFolder)
	manifest, err := speech.ReadManifest(dir)
	if err != nil || !manifest.Lists(file) {
		return web.Abort(http.StatusNotFound)
	}

	// The addresses carry no revision: the apps tell a new export by its
	// bundle.json, and check every file against it, so nothing is cached
	// without asking again.
	return web.File(filepath.Join(dir, filepath.FromSlash(file))).
		WithHeader("Cache-Control", "no-cache").
		WithHeader("Access-Control-Allow-Origin", "*").
		WithHeader("Cross-Origin-Resource-Policy", "cross-origin")
}
