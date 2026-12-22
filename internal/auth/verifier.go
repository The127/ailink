// Package auth decides who a request comes from.
package auth

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/coreos/go-oidc/v3/oidc"
)

// A username must not look like the name of an AI ("karo/api") or hold a space
// or an @, which would break mentions.
var usernamePattern = regexp.MustCompile(`^[\w.-]+$`)

// Verifier checks access tokens of one issuer for one client.
type Verifier struct {
	tokens *oidc.IDTokenVerifier
}

// NewVerifier reads the issuer's keys from its discovery document.
func NewVerifier(ctx context.Context, issuer, clientID string) (*Verifier, error) {
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("reaching the issuer %s: %w", issuer, err)
	}

	return &Verifier{tokens: provider.Verifier(&oidc.Config{ClientID: clientID})}, nil
}

// Username returns who the token belongs to. Keyline signs access tokens as
// JWTs, so they are checked like ID tokens.
func (v *Verifier) Username(ctx context.Context, token string) (string, error) {
	verified, err := v.tokens.Verify(ctx, token)
	if err != nil {
		return "", err
	}

	var claims struct {
		PreferredUsername string `json:"preferred_username"`
	}
	if err := verified.Claims(&claims); err != nil {
		return "", err
	}

	if !usernamePattern.MatchString(claims.PreferredUsername) {
		return "", errors.New("the token has no usable username")
	}

	return claims.PreferredUsername, nil
}
