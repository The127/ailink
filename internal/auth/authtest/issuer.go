// Package authtest is an OIDC issuer for tests.
package authtest

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// Issuer is a provider that logs in whoever it is told to.
type Issuer struct {
	URL string
	key *rsa.PrivateKey

	mu sync.Mutex
	// Claims replace the good ones in ID tokens, and UserInfo adds to the answer
	// of the user info endpoint.
	Claims   map[string]any
	UserInfo map[string]any
	codes    map[string]grant
	refresh  map[string]grant
	// Revoked are the refresh tokens a client gave back.
	Revoked []string
	// ClientAuth is how the client proved itself last: "assertion" or "secret".
	ClientAuth string
	// DropNonce leaves the nonce out of renewed ID tokens. The standard says it
	// should be left out, and some providers repeat it.
	DropNonce bool
	made      int
}

type grant struct{ username, nonce, challenge string }

// New returns an issuer that says it lives at url. Serve it there.
func New(url string) (*Issuer, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}

	return &Issuer{URL: url, key: key, codes: map[string]grant{}, refresh: map[string]grant{}}, nil
}

// NewFakeIssuer serves an issuer until the test ends.
func NewFakeIssuer(t testing.TB) *Issuer {
	issuer, err := New("")
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(issuer)
	t.Cleanup(server.Close)
	issuer.URL = server.URL

	return issuer
}

// ClientKey is a private key in PEM to register a client with.
func (i *Issuer) ClientKey() []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(i.key)})
}

// Forget makes every refresh token useless, like a provider that ends a login.
func (i *Issuer) Forget() {
	i.mu.Lock()
	defer i.mu.Unlock()

	i.refresh = map[string]grant{}
}

// ServeHTTP is the provider. Its authorization endpoint takes the user to log
// in from the parameter "user".
func (i *Issuer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	i.mu.Lock()
	defer i.mu.Unlock()

	switch r.URL.Path {
	case "/.well-known/openid-configuration":
		writeJSON(w, map[string]any{
			"issuer": i.URL, "jwks_uri": i.URL + "/keys",
			"authorization_endpoint": i.URL + "/authorize", "token_endpoint": i.URL + "/token",
			"userinfo_endpoint": i.URL + "/userinfo", "revocation_endpoint": i.URL + "/revoke",
			"end_session_endpoint": i.URL + "/logout", "scopes_supported": []string{"openid", "offline_access"},
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	case "/keys":
		writeJSON(w, map[string]any{"keys": []any{map[string]any{
			"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "test",
			"n": encode(i.key.N.Bytes()), "e": encode(big.NewInt(int64(i.key.E)).Bytes()),
		}}})
	case "/authorize":
		i.authorize(w, r)
	case "/token":
		i.token(w, r)
	case "/userinfo":
		username := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer access-")

		claims := map[string]any{"sub": "id-" + username}
		for name, value := range i.UserInfo {
			claims[name] = value
		}

		writeJSON(w, claims)
	case "/revoke":
		token := r.FormValue("token")
		i.Revoked = append(i.Revoked, token)
		delete(i.refresh, token)
	default:
		http.NotFound(w, r)
	}
}

func (i *Issuer) next(prefix string) string {
	i.made++
	return prefix + "-" + encode(big.NewInt(int64(i.made)).Bytes())
}

func (i *Issuer) authorize(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	back, err := url.Parse(query.Get("redirect_uri"))
	if err != nil || query.Get("user") == "" {
		http.Error(w, "say who logs in", http.StatusBadRequest)
		return
	}

	code := i.next("code")
	i.codes[code] = grant{username: query.Get("user"), nonce: query.Get("nonce"), challenge: query.Get("code_challenge")}
	back.RawQuery = url.Values{"code": {code}, "state": {query.Get("state")}}.Encode()
	// The test says where to go back to.
	http.Redirect(w, r, back.String(), http.StatusFound) //nolint:gosec
}

func (i *Issuer) token(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.FormValue("client_assertion") != "":
		i.ClientAuth = "assertion"
	default:
		i.ClientAuth = "secret"
	}

	var (
		found grant
		known bool
	)

	switch r.FormValue("grant_type") {
	case "authorization_code":
		found, known = i.codes[r.FormValue("code")]
		delete(i.codes, r.FormValue("code"))

		digest := sha256.Sum256([]byte(r.FormValue("code_verifier")))
		known = known && encode(digest[:]) == found.challenge
	case "refresh_token":
		found, known = i.refresh[r.FormValue("refresh_token")]
		// A refresh token works once.
		delete(i.refresh, r.FormValue("refresh_token"))

		if i.DropNonce {
			found.nonce = ""
		}
	}

	if !known {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})

		return
	}

	idToken, err := i.sign(found)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	refresh := i.next("refresh")
	i.refresh[refresh] = found
	writeJSON(w, map[string]any{
		"access_token": "access-" + found.username, "token_type": "Bearer", "expires_in": 3600,
		"refresh_token": refresh, "id_token": idToken,
	})
}

func (i *Issuer) sign(found grant) (string, error) {
	claims := map[string]any{
		"iss": i.URL, "aud": "ailink-web", "sub": "id-" + found.username, "nonce": found.nonce,
		"preferred_username": found.username, "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
	}
	for name, value := range i.Claims {
		claims[name] = value
	}

	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	signed := encode([]byte(`{"alg":"RS256","kid":"test"}`)) + "." + encode(payload)
	digest := sha256.Sum256([]byte(signed))

	signature, err := rsa.SignPKCS1v15(rand.Reader, i.key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}

	return signed + "." + encode(signature), nil
}

func writeJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func encode(data []byte) string { return base64.RawURLEncoding.EncodeToString(data) }
