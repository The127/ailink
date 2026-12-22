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

// FakeIssuer is an OIDC issuer for tests.
type FakeIssuer struct {
	URL string
	key *rsa.PrivateKey
}

// NewFakeIssuer serves discovery and keys until the test ends.
func NewFakeIssuer(t testing.TB) *FakeIssuer {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	issuer := &FakeIssuer{key: key}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body any = map[string]any{"issuer": issuer.URL, "jwks_uri": issuer.URL + "/keys",
			"id_token_signing_alg_values_supported": []string{"RS256"}}
		if r.URL.Path == "/keys" {
			body = map[string]any{"keys": []any{map[string]any{"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "test",
				"n": encode(key.N.Bytes()), "e": encode(big.NewInt(int64(key.E)).Bytes())}}}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(server.Close)
	issuer.URL = server.URL
	return issuer
}

// Token signs a token for the user. Claims in override replace the good ones.
func (f *FakeIssuer) Token(t testing.TB, username string, override map[string]any) string {
	claims := map[string]any{"iss": f.URL, "aud": "ailink-web", "sub": "id-" + username,
		"preferred_username": username, "exp": time.Now().Add(time.Hour).Unix()}
	for name, value := range override {
		claims[name] = value
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	signed := encode([]byte(`{"alg":"RS256","kid":"test"}`)) + "." + encode(payload)
	digest := sha256.Sum256([]byte(signed))
	signature, err := rsa.SignPKCS1v15(rand.Reader, f.key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return signed + "." + encode(signature)
}

func encode(data []byte) string { return base64.RawURLEncoding.EncodeToString(data) }
