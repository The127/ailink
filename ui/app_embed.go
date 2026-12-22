//go:build embedui

// Package ui holds the built browser app.
package ui

import (
	"embed"
	"io/fs"
)

// Without all:, the embed leaves out files that start with _ or a dot, which a
// bundler may name its chunks.
//
//go:embed all:dist
var dist embed.FS

// App is the browser app built into the program.
func App() fs.FS {
	app, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}

	return app
}
