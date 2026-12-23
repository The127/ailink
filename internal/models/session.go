package models

import (
	"time"

	"github.com/gofrs/uuid/v5"
)

// SessionLifetime is how long one login lasts at most, however often the
// provider renews it.
const SessionLifetime = 14 * 24 * time.Hour

// RenewalClaim is how long one request has to renew a session before another
// one may try.
const RenewalClaim = 30 * time.Second

// Login is what the provider said about someone who logged in.
type Login struct {
	Username string
	// IDToken is what the provider wants back to end its own login.
	IDToken      string
	RefreshToken string
	// Nonce ties ID tokens to this login.
	Nonce string
	// ValidUntil is when the provider has to be asked again.
	ValidUntil time.Time
}

// Session is one browser that is logged in.
type Session struct {
	ID        uuid.UUID
	TokenHash string
	Username  string
	IDToken   string
	// RefreshToken is empty if the provider sends none. The session then ends
	// at ValidUntil.
	RefreshToken string
	// Nonce is what a renewed ID token may repeat.
	Nonce string
	// ValidUntil, RenewingUntil and ExpiresAt are in Unix seconds, so that the
	// database can compare them.
	ValidUntil int64
	// RenewingUntil is set while a request asks the provider to renew.
	RenewingUntil int64
	// RenewalFailed says that the last attempt didn't get an answer, so the
	// login isn't taken on trust while the next one runs.
	RenewalFailed bool
	ExpiresAt     int64
	Version       int
}
