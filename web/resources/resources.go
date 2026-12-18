package resources

import (
	"embed"
	"io/fs"
)

//go:embed views docs courses
var files embed.FS

var Views, _ = fs.Sub(files, "views")

// Docs holds the documentation's MDX pages (package docs).
var Docs, _ = fs.Sub(files, "docs")

// Courses holds the guided courses, one folder each (package guided).
var Courses, _ = fs.Sub(files, "courses")
