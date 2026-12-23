package commands

import (
	"ailink/internal/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/go-random"
	"github.com/The127/golinq/linq"
)

// StartSession stores that a browser logged in.
type StartSession struct {
	Login models.Login
}

// StartSessionResult is the secret the browser keeps.
type StartSessionResult struct {
	Token string
}

// StartSessionHandler handles StartSession.
type StartSessionHandler struct {
	db     *linq.DB
	clock  clock.Service
	random random.Service
	ids    uuid.Generator
}

// NewStartSessionHandler returns the handler.
func NewStartSessionHandler(db *linq.DB, clock clock.Service, random random.Service, ids uuid.Generator) *StartSessionHandler {
	return &StartSessionHandler{db: db, clock: clock, random: random, ids: ids}
}

// Handle stores the session and drops the ones that are over.
func (h *StartSessionHandler) Handle(ctx context.Context, command StartSession) (StartSessionResult, error) {
	id, err := h.ids.NewV7()
	if err != nil {
		return StartSessionResult{}, fmt.Errorf("making an ID for the session: %w", err)
	}

	token := h.random.Text() + h.random.Text()
	login := command.Login
	now := h.clock.Now()

	err = saveWithRetry(ctx, h.db, func(session *linq.Session) error {
		ended, err := session.Source[models.Session]().
			Where(func(s models.Session) bool { return s.ExpiresAt <= now.Unix() }).
			ToList(ctx)
		if err != nil {
			return fmt.Errorf("reading the sessions that are over: %w", err)
		}

		for _, old := range ended {
			if err := session.Remove(old); err != nil {
				return err
			}
		}

		return session.Add(&models.Session{
			ID: id, TokenHash: models.HashSecret(token), Username: login.Username,
			IDToken: login.IDToken, RefreshToken: login.RefreshToken, Nonce: login.Nonce,
			ValidUntil: login.ValidUntil.Unix(), ExpiresAt: now.Add(models.SessionLifetime).Unix(),
		})
	})
	if err != nil {
		return StartSessionResult{}, fmt.Errorf("storing the session: %w", err)
	}

	return StartSessionResult{Token: token}, nil
}
