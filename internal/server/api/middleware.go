package api

import (
	"net/http"
	"net/url"
)

// securityHeaders keeps foreign code out of a page that holds a JWT access token.
func securityHeaders(issuer string) func(next http.Handler) http.Handler {
	connect := "'self'"
	if issuerURL, err := url.Parse(issuer); err == nil && issuerURL.Host != "" {
		connect += " " + issuerURL.Scheme + "://" + issuerURL.Host
	}

	// The page fetches the images of the messages with its login and shows them from
	// its own memory, which is what blob: stands for. Nothing else may come from there.
	policy := "default-src 'self'; img-src 'self' blob:; connect-src " + connect + "; base-uri 'none'; frame-ancestors 'none'; object-src 'none'"

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			response.Header().Set("Content-Security-Policy", policy)
			response.Header().Set("X-Content-Type-Options", "nosniff")
			response.Header().Set("Referrer-Policy", "no-referrer")
			next.ServeHTTP(response, request)
		})
	}
}
