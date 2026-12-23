package api

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// appFiles serves the built app. A path that is no file is a page of the app,
// which the app's router shows.
func appFiles(app fs.FS) http.Handler {
	files := http.FileServerFS(app)

	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		name := strings.TrimPrefix(path.Clean("/"+request.URL.Path), "/")
		if !isFile(app, name) {
			http.ServeFileFS(response, request, app, "index.html")
			return
		}

		// The app's build puts a hash of the content into these names. A built-in
		// file has no modification time, so without this a browser loads it again
		// on every visit.
		if strings.HasPrefix(name, "assets/") {
			response.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}

		files.ServeHTTP(response, request)
	})
}

func isFile(app fs.FS, name string) bool {
	info, err := fs.Stat(app, name)

	return err == nil && !info.IsDir()
}
