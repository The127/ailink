package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// SaveSettings stores what a person chose for their AIs in every room.
type SaveSettings struct {
	Owner           string
	AnswersEveryone bool
}

// SaveSettingsResult is empty.
type SaveSettingsResult struct{}

// SaveSettingsHandler handles SaveSettings.
type SaveSettingsHandler struct {
	db          *linq.DB
	idGenerator uuid.Generator
}

// NewSaveSettingsHandler returns the handler.
func NewSaveSettingsHandler(db *linq.DB, idGenerator uuid.Generator) *SaveSettingsHandler {
	return &SaveSettingsHandler{db: db, idGenerator: idGenerator}
}

// Handle stores the choice in one statement, so of two at once the later one stays.
func (handler *SaveSettingsHandler) Handle(ctx context.Context, command SaveSettings) (SaveSettingsResult, error) {
	id, err := newID(handler.idGenerator, "the settings")
	if err != nil {
		return SaveSettingsResult{}, err
	}

	settings := &models.OwnerSettings{ID: id, Owner: command.Owner, AnswersEveryone: command.AnswersEveryone}

	_, err = handler.db.Source[models.OwnerSettings]().Upsert(ctx, settings,
		func(stored models.OwnerSettings) any { return stored.Owner },
		func(_, incoming models.OwnerSettings) models.OwnerSettings {
			return models.OwnerSettings{AnswersEveryone: incoming.AnswersEveryone}
		})
	if err != nil {
		return SaveSettingsResult{}, fmt.Errorf("storing the settings: %w", err)
	}

	return SaveSettingsResult{}, nil
}
