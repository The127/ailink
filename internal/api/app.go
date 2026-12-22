package api

import (
	"net/http"
	"net/url"
	"path/filepath"
)

// appFiles serves the built app. A path that is no file is a page of the app,
// which the app's router shows.
func appFiles(folder string) http.Handler {
	// http.Dir keeps a path from leaving the folder.
	root := http.Dir(folder)
	files := http.FileServer(root)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isFile(root, r.URL.Path) {
			http.ServeFile(w, r, filepath.Join(folder, "index.html"))
			return
		}

		files.ServeHTTP(w, r)
	})
}

func isFile(root http.FileSystem, name string) bool {
	file, err := root.Open(name)
	if err != nil {
		return false
	}

	defer func() { _ = file.Close() }()

	info, err := file.Stat()

	return err == nil && !info.IsDir()
}

// securityHeaders keeps foreign code out of a page that holds a login token.
func securityHeaders(issuer string, next http.Handler) http.Handler {
	connect := "'self'"
	if issuerURL, err := url.Parse(issuer); err == nil && issuerURL.Host != "" {
		connect += " " + issuerURL.Scheme + "://" + issuerURL.Host
	}

	policy := "default-src 'self'; connect-src " + connect + "; base-uri 'none'; frame-ancestors 'none'; object-src 'none'"

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", policy)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}
