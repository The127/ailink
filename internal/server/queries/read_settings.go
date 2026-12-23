package queries

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
)

// ReadSettings asks for what a person chose for their AIs in every room.
type ReadSettings struct {
	Owner string
}

// ReadSettingsResult holds the choice.
type ReadSettingsResult struct {
	AnswersEveryone bool
}

// ReadSettingsHandler handles ReadSettings.
type ReadSettingsHandler struct {
	db *linq.DB
}

// NewReadSettingsHandler returns the handler.
func NewReadSettingsHandler(db *linq.DB) *ReadSettingsHandler { return &ReadSettingsHandler{db: db} }

// Handle reads the choice. Someone who never chose is asked first.
func (handler *ReadSettingsHandler) Handle(ctx context.Context, query ReadSettings) (ReadSettingsResult, error) {
	settings, err := handler.db.NewSession().Source[models.OwnerSettings]().AsNoTracking().
		Where(func(stored models.OwnerSettings) bool { return stored.Owner == query.Owner }).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return ReadSettingsResult{}, nil
	}

	if err != nil {
		return ReadSettingsResult{}, fmt.Errorf("reading the settings: %w", err)
	}

	return ReadSettingsResult{AnswersEveryone: settings.AnswersEveryone}, nil
}
