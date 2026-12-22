// Package web serves the browser app and its API.
package web

import (
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"

	"ailink/internal/auth"
	"ailink/internal/rooms"
)

// Config is what the server needs.
type Config struct {
	Store    *rooms.Store
	Verifier *auth.Verifier
	// Issuer and ClientID tell the browser where to log in.
	Issuer   string
	ClientID string
	// UI is the folder with the built browser app.
	UI string
}

// Handler serves the API under /api and the browser app everywhere else.
func Handler(config Config) http.Handler {
	mux := http.NewServeMux()
	routeAPI(mux, config)
	mux.Handle("/", appFiles(config.UI))
	return securityHeaders(config.Issuer, mux)
}

// appFiles serves the built app. A path that is no file is a page of the app,
// which the app's router shows.
func appFiles(folder string) http.Handler {
	files := http.FileServer(http.Dir(folder))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info, err := os.Stat(filepath.Join(folder, filepath.FromSlash(path.Clean("/"+r.URL.Path))))
		if err != nil || info.IsDir() {
			http.ServeFile(w, r, filepath.Join(folder, "index.html"))
			return
		}
		files.ServeHTTP(w, r)
	})
}

// securityHeaders keeps foreign code out of a page that holds a login token.
func securityHeaders(issuer string, next http.Handler) http.Handler {
	connect := "'self'"
	if issuerURL, err := url.Parse(issuer); err == nil {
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
