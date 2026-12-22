//go:build !embedui

// Package ui holds the built browser app.
package ui

import "io/fs"

// App is the browser app built into the program. It is nil here, because the
// app is only built in with the build tag embedui. Without the tag, Go builds
// and tests don't need the app to be built first.
func App() fs.FS {
	return nil
}
