package api

import (
	"net/http"
	"net/url"
)

// maxBodyBytes is how much of a body a handler can read.
const maxBodyBytes = 64 << 10

// middleware runs before a handler, and decides whether the handler runs.
type middleware func(next http.Handler) http.Handler

// securityHeaders keeps foreign code out of a page that holds a JWT access token.
func securityHeaders(issuer string) middleware {
	connect := "'self'"
	if issuerURL, err := url.Parse(issuer); err == nil && issuerURL.Host != "" {
		connect += " " + issuerURL.Scheme + "://" + issuerURL.Host
	}

	policy := "default-src 'self'; connect-src " + connect + "; base-uri 'none'; frame-ancestors 'none'; object-src 'none'"

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			response.Header().Set("Content-Security-Policy", policy)
			response.Header().Set("X-Content-Type-Options", "nosniff")
			response.Header().Set("Referrer-Policy", "no-referrer")
			next.ServeHTTP(response, request)
		})
	}
}

func limitBody(next http.Handler) http.Handler {
	return http.MaxBytesHandler(next, maxBodyBytes)
}
