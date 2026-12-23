package commands

import (
	"ailink/internal/models"
	"context"
	"errors"
	"log"

	"github.com/The127/golinq/linq"
)

// EndSession logs a browser out.
type EndSession struct {
	Token string
}

// EndSessionResult is what the provider needs to end its own login. It is empty
// if the browser wasn't logged in.
type EndSessionResult struct {
	IDToken string
}

// EndSessionHandler handles EndSession.
type EndSessionHandler struct {
	db      *linq.DB
	renewer LoginRenewer
}

// NewEndSessionHandler returns the handler.
func NewEndSessionHandler(db *linq.DB, renewer LoginRenewer) *EndSessionHandler {
	return &EndSessionHandler{db: db, renewer: renewer}
}

// Handle removes the session and revokes its refresh token.
func (h *EndSessionHandler) Handle(ctx context.Context, command EndSession) (EndSessionResult, error) {
	removed, err := removeSession(ctx, h.db, models.HashSecret(command.Token))
	if errors.Is(err, models.ErrNoSession) {
		return EndSessionResult{}, nil
	}

	if err != nil {
		return EndSessionResult{}, err
	}

	if removed.RefreshToken != "" {
		// The session is gone either way, so the logout doesn't fail on this.
		if err := h.renewer.Revoke(ctx, removed.RefreshToken); err != nil {
			log.Printf("revoking a refresh token: %v", err)
		}
	}

	return EndSessionResult{IDToken: removed.IDToken}, nil
}
