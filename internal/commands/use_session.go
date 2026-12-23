package commands

import (
	"ailink/internal/models"
	"context"
	"errors"
	"fmt"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// LoginRenewer asks the provider about logins it gave.
type LoginRenewer interface {
	// Renew returns models.ErrLoginRefused if the login is over.
	Renew(ctx context.Context, refreshToken, nonce string) (models.Login, error)
	Revoke(ctx context.Context, refreshToken string) error
}

var errRenewalOpen = errors.New("the login is being renewed, try again")

// UseSession asks who a browser is. It renews the login first if that is due.
type UseSession struct {
	Token string
}

// UseSessionResult is who is logged in.
type UseSessionResult struct {
	Username string
}

// UseSessionHandler handles UseSession.
type UseSessionHandler struct {
	db      *linq.DB
	clock   clock.Service
	renewer LoginRenewer
}

// NewUseSessionHandler returns the handler.
func NewUseSessionHandler(db *linq.DB, clock clock.Service, renewer LoginRenewer) *UseSessionHandler {
	return &UseSessionHandler{db: db, clock: clock, renewer: renewer}
}

// Handle looks the session up.
func (h *UseSessionHandler) Handle(ctx context.Context, command UseSession) (UseSessionResult, error) {
	session := h.db.NewSession()

	found, err := findSession(ctx, session, models.HashSecret(command.Token))
	if err != nil {
		return UseSessionResult{}, err
	}

	now := h.clock.Now().Unix()
	current := UseSessionResult{Username: found.Username}

	switch {
	case now >= found.ExpiresAt:
		return UseSessionResult{}, models.ErrNoSession
	case now < found.ValidUntil:
		return current, nil
	case found.RefreshToken == "":
		return UseSessionResult{}, models.ErrNoSession
	// Someone else is asking the provider right now.
	case now < found.RenewingUntil:
		if found.RenewalFailed {
			return UseSessionResult{}, errRenewalOpen
		}

		return current, nil
	}

	// The claim: only the request whose save gets through may use the token.
	found.RenewingUntil = now + int64(models.RenewalClaim.Seconds())

	if err := session.SaveChanges(ctx); errors.Is(err, linq.ErrConcurrencyConflict) {
		return h.Handle(ctx, command)
	} else if err != nil {
		return UseSessionResult{}, fmt.Errorf("claiming the renewal: %w", err)
	}

	return h.renew(ctx, session, found)
}

func (h *UseSessionHandler) renew(ctx context.Context, session *linq.Session, found *models.Session) (UseSessionResult, error) {
	// A browser that goes away must not lose the new refresh token.
	ctx = context.WithoutCancel(ctx)

	login, err := h.renewer.Renew(ctx, found.RefreshToken, found.Nonce)
	if errors.Is(err, models.ErrLoginRefused) {
		if _, err := removeSession(ctx, h.db, found.TokenHash); err != nil && !errors.Is(err, models.ErrNoSession) {
			return UseSessionResult{}, err
		}

		return UseSessionResult{}, models.ErrNoSession
	}

	if err != nil {
		// Frees the claim, so that the next request tries again.
		found.RenewingUntil, found.RenewalFailed = 0, true

		if saveErr := session.SaveChanges(ctx); saveErr != nil && !errors.Is(saveErr, linq.ErrConcurrencyConflict) {
			err = errors.Join(err, saveErr)
		}

		return UseSessionResult{}, fmt.Errorf("renewing the login: %w", err)
	}

	found.ValidUntil, found.RenewingUntil, found.RenewalFailed = login.ValidUntil.Unix(), 0, false
	if login.RefreshToken != "" {
		found.RefreshToken = login.RefreshToken
	}

	if login.IDToken != "" {
		found.IDToken = login.IDToken
	}

	err = session.SaveChanges(ctx)
	if errors.Is(err, linq.ErrConcurrencyConflict) {
		// Someone logged out meanwhile, so the new token must not stay valid.
		return UseSessionResult{}, errors.Join(models.ErrNoSession, h.renewer.Revoke(ctx, found.RefreshToken))
	}

	if err != nil {
		return UseSessionResult{}, fmt.Errorf("storing the renewed login: %w", err)
	}

	return UseSessionResult{Username: found.Username}, nil
}

func findSession(ctx context.Context, session *linq.Session, tokenHash string) (*models.Session, error) {
	found, err := session.Source[models.Session]().
		Where(func(s models.Session) bool { return s.TokenHash == tokenHash }).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, models.ErrNoSession
	}

	if err != nil {
		return nil, fmt.Errorf("reading the session: %w", err)
	}

	return found, nil
}

// removeSession deletes a session and returns what it held last.
func removeSession(ctx context.Context, db *linq.DB, tokenHash string) (models.Session, error) {
	var removed models.Session

	err := saveWithRetry(ctx, db, func(session *linq.Session) error {
		found, err := findSession(ctx, session, tokenHash)
		if err != nil {
			return err
		}

		removed = *found

		return session.Remove(found)
	})

	return removed, err
}
