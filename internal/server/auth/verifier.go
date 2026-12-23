// Package auth decides who a request comes from.
package auth

import (
	"context"
	"fmt"
	"regexp"

	"github.com/coreos/go-oidc/v3/oidc"
)

// A username must not look like the name of an AI ("karo/api") or hold a space
// or an @, which would break mentions.
var usernamePattern = regexp.MustCompile(`^[\w.-]+$`)

// Verifier checks access tokens of one issuer for one audience. They have to be
// JWTs, so they can be checked like ID tokens.
type Verifier struct {
	tokens        *oidc.IDTokenVerifier
	usernameClaim string
}

// NewVerifier reads the issuer's keys from its discovery document.
func NewVerifier(ctx context.Context, issuer, audience, usernameClaim string) (*Verifier, error) {
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("reaching the issuer %s: %w", issuer, err)
	}

	return &Verifier{tokens: provider.Verifier(&oidc.Config{ClientID: audience}), usernameClaim: usernameClaim}, nil
}

// Username returns who the token belongs to.
func (verifier *Verifier) Username(ctx context.Context, token string) (string, error) {
	verified, err := verifier.tokens.Verify(ctx, token)
	if err != nil {
		return "", err
	}

	var claims map[string]any
	if err := verified.Claims(&claims); err != nil {
		return "", err
	}

	username, _ := claims[verifier.usernameClaim].(string)
	if !usernamePattern.MatchString(username) {
		return "", fmt.Errorf("the claim %q holds no usable username", verifier.usernameClaim)
	}

	return username, nil
}
