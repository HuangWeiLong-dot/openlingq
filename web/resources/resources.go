package resources

import (
	"embed"
	"io/fs"
)

//go:embed views docs
var files embed.FS

var Views, _ = fs.Sub(files, "views")

// Docs holds the documentation's MDX pages (package docs).
var Docs, _ = fs.Sub(files, "docs")
