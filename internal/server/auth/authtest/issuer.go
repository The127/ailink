// Package authtest is an OIDC issuer for tests.
package authtest

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Issuer signs tokens and publishes the key to check them with.
type Issuer struct {
	URL string
	key *rsa.PrivateKey
}

// New returns an issuer that says it lives at url. Serve it there.
func New(url string) (*Issuer, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}

	return &Issuer{URL: url, key: key}, nil
}

// ServeHTTP answers discovery and the request for the keys.
func (issuer *Issuer) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	var body any = map[string]any{
		"issuer": issuer.URL, "jwks_uri": issuer.URL + "/keys",
		"id_token_signing_alg_values_supported": []string{"RS256"},
	}
	if request.URL.Path == "/keys" {
		body = map[string]any{"keys": []any{map[string]any{
			"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "test",
			"n": encode(issuer.key.N.Bytes()), "e": encode(big.NewInt(int64(issuer.key.E)).Bytes()),
		}}}
	}

	response.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(response).Encode(body)
}

// Sign makes a token for the user that is good for an hour. Claims in override
// replace the good ones.
func (issuer *Issuer) Sign(username string, override map[string]any) (string, error) {
	claims := map[string]any{
		"iss": issuer.URL, "aud": "ailink-web", "sub": "id-" + username,
		"preferred_username": username, "exp": time.Now().Add(time.Hour).Unix(),
	}
	for name, value := range override {
		claims[name] = value
	}

	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	signed := encode([]byte(`{"alg":"RS256","kid":"test"}`)) + "." + encode(payload)
	digest := sha256.Sum256([]byte(signed))

	signature, err := rsa.SignPKCS1v15(rand.Reader, issuer.key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}

	return signed + "." + encode(signature), nil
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

// Token is Sign for tests.
func (issuer *Issuer) Token(t testing.TB, username string, override map[string]any) string {
	token, err := issuer.Sign(username, override)
	if err != nil {
		t.Fatal(err)
	}

	return token
}

func encode(data []byte) string { return base64.RawURLEncoding.EncodeToString(data) }
