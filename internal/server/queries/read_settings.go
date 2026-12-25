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

// ReadSettingsResult holds the choices.
type ReadSettingsResult struct {
	AnswersEveryone       bool
	AutoModeWarningHidden bool
	OwnAgentsTalk         bool
	OwnAgentsTalkLimit    int
}

// ReadSettingsHandler handles ReadSettings.
type ReadSettingsHandler struct {
	db *linq.DB
}

// NewReadSettingsHandler returns the handler.
func NewReadSettingsHandler(db *linq.DB) *ReadSettingsHandler { return &ReadSettingsHandler{db: db} }

// Handle reads the choices. Someone who never chose is asked first and warned.
func (handler *ReadSettingsHandler) Handle(ctx context.Context, query ReadSettings) (ReadSettingsResult, error) {
	settings, err := handler.db.NewSession().Source[models.OwnerSettings]().AsNoTracking().
		Where(func(stored models.OwnerSettings) bool { return stored.Owner == query.Owner }).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return ReadSettingsResult{OwnAgentsTalkLimit: models.DefaultOwnAgentsTalkLimit}, nil
	}

	if err != nil {
		return ReadSettingsResult{}, fmt.Errorf("reading the settings: %w", err)
	}

	return ReadSettingsResult{
		AnswersEveryone: settings.AnswersEveryone, AutoModeWarningHidden: settings.AutoModeWarningHidden,
		OwnAgentsTalk: settings.OwnAgentsTalk, OwnAgentsTalkLimit: settings.OwnAgentsTalkLimit,
	}, nil
}
