package auth_test

import (
	"ailink/internal/auth"
	"ailink/internal/auth/authtest"
	"ailink/internal/models"
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var attempt = auth.Attempt{State: "state", Nonce: "nonce", Verifier: "a-verifier-that-is-long-enough-for-pkce-to-take-it"}

func connect(t *testing.T, issuer *authtest.Issuer, change func(*auth.Settings)) *auth.Provider {
	t.Helper()

	settings := auth.Settings{
		Issuer: issuer.URL, ClientID: "ailink-web", ClientKey: issuer.ClientKey(), ClientKeyID: "key",
		UsernameClaim: "preferred_username", PublicURL: "http://localhost:8765",
	}
	if change != nil {
		change(&settings)
	}

	provider, err := auth.New(t.Context(), settings)
	require.NoError(t, err)

	return provider
}

// code goes to the provider as the browser would and returns the code it gets.
func code(t *testing.T, provider *auth.Provider, user string) string {
	t.Helper()

	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, provider.LoginURL(attempt)+"&user="+url.QueryEscape(user), nil)
	require.NoError(t, err)

	response, err := client.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())

	back, err := response.Location()
	require.NoError(t, err)

	return back.Query().Get("code")
}

func TestALoginWithAPrivateKeyNamesItsUser(t *testing.T) {
	t.Parallel()

	// arrange
	issuer := authtest.NewFakeIssuer(t)
	provider := connect(t, issuer, nil)

	// act
	login, err := provider.Exchange(t.Context(), code(t, provider, "karo"), attempt)

	// assert
	require.NoError(t, err)
	assert.Equal(t, "karo", login.Username)
	assert.NotEmpty(t, login.RefreshToken)
	assert.Equal(t, "assertion", issuer.ClientAuth)
}

func TestALoginWorksWithAClientSecret(t *testing.T) {
	t.Parallel()

	// arrange
	issuer := authtest.NewFakeIssuer(t)
	provider := connect(t, issuer, func(s *auth.Settings) { s.ClientKey, s.ClientSecret = nil, "secret" })

	// act
	_, err := provider.Exchange(t.Context(), code(t, provider, "karo"), attempt)

	// assert
	require.NoError(t, err)
	assert.Equal(t, "secret", issuer.ClientAuth)
}

func TestTheUsernameMayComeFromTheUserInfo(t *testing.T) {
	t.Parallel()

	// arrange
	issuer := authtest.NewFakeIssuer(t)
	issuer.Claims = map[string]any{"preferred_username": ""}
	issuer.UserInfo = map[string]any{"preferred_username": "sam"}
	provider := connect(t, issuer, nil)

	// act
	login, err := provider.Exchange(t.Context(), code(t, provider, "karo"), attempt)

	// assert
	require.NoError(t, err)
	assert.Equal(t, "sam", login.Username)
}

func TestBadLoginsAreRefused(t *testing.T) {
	t.Parallel()

	for name, claims := range map[string]map[string]any{
		"for another app":     {"aud": "other"},
		"from another try":    {"nonce": "other"},
		"expired":             {"exp": 1},
		"from another issuer": {"iss": "https://other.example.com"},
		// A slash is how AIs are named, so a user with one could pose as an AI.
		"a name like an AI": {"preferred_username": "karo/api"},
		"a name with space": {"preferred_username": "karo api"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// arrange
			issuer := authtest.NewFakeIssuer(t)
			issuer.Claims = claims
			provider := connect(t, issuer, nil)

			// act
			_, err := provider.Exchange(t.Context(), code(t, provider, "karo"), attempt)

			// assert
			assert.Error(t, err)
		})
	}
}

func TestARenewalWorksWithAndWithoutTheNonce(t *testing.T) {
	t.Parallel()

	for name, drop := range map[string]bool{"repeated": false, "left out": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// arrange
			issuer := authtest.NewFakeIssuer(t)
			issuer.DropNonce = drop
			provider := connect(t, issuer, nil)
			login, err := provider.Exchange(t.Context(), code(t, provider, "karo"), attempt)
			require.NoError(t, err)

			// act
			_, err = provider.Renew(t.Context(), login.RefreshToken, attempt.Nonce)

			// assert
			assert.NoError(t, err)
		})
	}
}

func TestARenewalEndsWithTheProvidersLogin(t *testing.T) {
	t.Parallel()

	// arrange
	issuer := authtest.NewFakeIssuer(t)
	provider := connect(t, issuer, nil)
	login, err := provider.Exchange(t.Context(), code(t, provider, "karo"), attempt)
	require.NoError(t, err)

	issuer.Forget()

	// act
	_, err = provider.Renew(t.Context(), login.RefreshToken, attempt.Nonce)

	// assert
	assert.ErrorIs(t, err, models.ErrLoginRefused)
}

func TestRevokingGivesTheTokenBack(t *testing.T) {
	t.Parallel()

	// arrange
	issuer := authtest.NewFakeIssuer(t)
	provider := connect(t, issuer, nil)

	// act
	err := provider.Revoke(t.Context(), "a-token")

	// assert
	require.NoError(t, err)
	assert.Equal(t, []string{"a-token"}, issuer.Revoked)
}
