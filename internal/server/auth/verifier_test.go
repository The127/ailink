package auth_test

import (
	"ailink/internal/server/auth"
	"ailink/internal/server/auth/authtest"
	"context"
	"testing"
	"time"
)

func newVerifier(t *testing.T, issuer *authtest.Issuer) *auth.Verifier {
	verifier, err := auth.NewVerifier(context.Background(), issuer.URL, "ailink-web", "preferred_username")
	if err != nil {
		t.Fatal(err)
	}

	return verifier
}

func TestGoodTokenNamesItsUser(t *testing.T) {
	issuer := authtest.NewFakeIssuer(t)

	username, err := newVerifier(t, issuer).Username(context.Background(), issuer.Token(t, "karo", nil))

	if err != nil || username != "karo" {
		t.Fatalf("got %q, %v", username, err)
	}
}

func TestBadTokensAreRefused(t *testing.T) {
	issuer, stranger := authtest.NewFakeIssuer(t), authtest.NewFakeIssuer(t)

	verifier := newVerifier(t, issuer)
	for name, token := range map[string]string{
		"empty":   "",
		"expired": issuer.Token(t, "karo", map[string]any{"exp": time.Now().Add(-time.Minute).Unix()}),
		// Without an end it would keep the AIs of a deleted account alive for ever.
		"never expiring":         issuer.Token(t, "karo", map[string]any{"exp": nil}),
		"for another app":        issuer.Token(t, "karo", map[string]any{"aud": "other"}),
		"signed by someone else": stranger.Token(t, "karo", map[string]any{"iss": issuer.URL}),
		"no username":            issuer.Token(t, "", nil),
		// A slash is how AIs are named, so a user with one could pose as an AI.
		"a name like an AI": issuer.Token(t, "karo/api", nil),
		"a name with space": issuer.Token(t, "karo api", nil),
	} {
		t.Run(name, func(t *testing.T) {
			if username, err := verifier.Username(context.Background(), token); err == nil {
				t.Fatalf("accepted as %q", username)
			}
		})
	}
}

func TestTheAudienceAndTheUsernameClaimCanBeSet(t *testing.T) {
	issuer := authtest.NewFakeIssuer(t)

	verifier, err := auth.NewVerifier(context.Background(), issuer.URL, "ailink-api", "name")
	if err != nil {
		t.Fatal(err)
	}

	token := issuer.Token(t, "", map[string]any{"aud": []string{"ailink-api", "account"}, "name": "karo"})

	username, err := verifier.Username(context.Background(), token)

	if err != nil || username != "karo" {
		t.Fatalf("got %q, %v", username, err)
	}
}
