package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// SaveOwnAgentsTalk stores whether a person's AIs reach each other without asking
// the person, in every room.
type SaveOwnAgentsTalk struct {
	Owner   string
	Allowed bool
}

// SaveOwnAgentsTalkResult is empty.
type SaveOwnAgentsTalkResult struct{}

// SaveOwnAgentsTalkHandler handles SaveOwnAgentsTalk.
type SaveOwnAgentsTalkHandler struct {
	db          *linq.DB
	idGenerator uuid.Generator
}

// NewSaveOwnAgentsTalkHandler returns the handler.
func NewSaveOwnAgentsTalkHandler(db *linq.DB, idGenerator uuid.Generator) *SaveOwnAgentsTalkHandler {
	return &SaveOwnAgentsTalkHandler{db: db, idGenerator: idGenerator}
}

// Handle stores the choice in one statement, so of two at once the later one
// stays. It leaves the person's other settings as they are.
func (handler *SaveOwnAgentsTalkHandler) Handle(ctx context.Context, command SaveOwnAgentsTalk) (SaveOwnAgentsTalkResult, error) {
	id, err := newID(handler.idGenerator, "the settings")
	if err != nil {
		return SaveOwnAgentsTalkResult{}, err
	}

	settings := models.NewOwnerSettings(id, command.Owner)
	settings.OwnAgentsTalk = command.Allowed

	_, err = handler.db.Source[models.OwnerSettings]().Upsert(ctx, settings,
		func(stored models.OwnerSettings) any { return stored.Owner },
		func(_, incoming models.OwnerSettings) models.OwnerSettings {
			return models.OwnerSettings{OwnAgentsTalk: incoming.OwnAgentsTalk}
		})
	if err != nil {
		return SaveOwnAgentsTalkResult{}, fmt.Errorf("storing the settings: %w", err)
	}

	return SaveOwnAgentsTalkResult{}, nil
}
