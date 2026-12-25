package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// SaveAutoModeWarning stores whether a person is warned that a session of theirs
// is in auto mode.
type SaveAutoModeWarning struct {
	Owner  string
	Hidden bool
}

// SaveAutoModeWarningResult is empty.
type SaveAutoModeWarningResult struct{}

// SaveAutoModeWarningHandler handles SaveAutoModeWarning.
type SaveAutoModeWarningHandler struct {
	db          *linq.DB
	idGenerator uuid.Generator
}

// NewSaveAutoModeWarningHandler returns the handler.
func NewSaveAutoModeWarningHandler(db *linq.DB, idGenerator uuid.Generator) *SaveAutoModeWarningHandler {
	return &SaveAutoModeWarningHandler{db: db, idGenerator: idGenerator}
}

// Handle stores the choice in one statement, so of two at once the later one
// stays. It leaves the person's other settings as they are.
func (handler *SaveAutoModeWarningHandler) Handle(ctx context.Context, command SaveAutoModeWarning) (SaveAutoModeWarningResult, error) {
	id, err := newID(handler.idGenerator, "the settings")
	if err != nil {
		return SaveAutoModeWarningResult{}, err
	}

	settings := models.NewOwnerSettings(id, command.Owner)
	settings.AutoModeWarningHidden = command.Hidden

	_, err = handler.db.Source[models.OwnerSettings]().Upsert(ctx, settings,
		func(stored models.OwnerSettings) any { return stored.Owner },
		func(_, incoming models.OwnerSettings) models.OwnerSettings {
			return models.OwnerSettings{AutoModeWarningHidden: incoming.AutoModeWarningHidden}
		})
	if err != nil {
		return SaveAutoModeWarningResult{}, fmt.Errorf("storing the settings: %w", err)
	}

	return SaveAutoModeWarningResult{}, nil
}
