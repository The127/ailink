package queries

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
)

// CheckUsername asks whether someone with that name has ever used ailink, so that
// whoever invites them notices a typing mistake.
type CheckUsername struct {
	Username string
}

// CheckUsernameResult doesn't say when they used it, because everyone who can log in
// may ask.
type CheckUsernameResult struct {
	HasUsedAilink bool
}

// CheckUsernameHandler handles CheckUsername.
type CheckUsernameHandler struct {
	db *linq.DB
}

// NewCheckUsernameHandler returns the handler.
func NewCheckUsernameHandler(db *linq.DB) *CheckUsernameHandler { return &CheckUsernameHandler{db: db} }

// Handle looks for a stored use. An invite alone stores none.
func (handler *CheckUsernameHandler) Handle(ctx context.Context, query CheckUsername) (CheckUsernameResult, error) {
	hasUsedAilink, err := handler.db.Source[models.Owner]().
		Where(func(owner models.Owner) bool { return owner.Name == query.Username }).
		Exists(ctx)
	if err != nil {
		return CheckUsernameResult{}, fmt.Errorf("looking for the username: %w", err)
	}

	return CheckUsernameResult{HasUsedAilink: hasUsedAilink}, nil
}
