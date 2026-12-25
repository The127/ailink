package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// SaveOwnAgentsTalkLimit stores how many messages a person's AIs can send each
// other in a row in a room.
type SaveOwnAgentsTalkLimit struct {
	Owner string
	Limit int
}

// SaveOwnAgentsTalkLimitResult is empty.
type SaveOwnAgentsTalkLimitResult struct{}

// SaveOwnAgentsTalkLimitHandler handles SaveOwnAgentsTalkLimit.
type SaveOwnAgentsTalkLimitHandler struct {
	db          *linq.DB
	idGenerator uuid.Generator
}

// NewSaveOwnAgentsTalkLimitHandler returns the handler.
func NewSaveOwnAgentsTalkLimitHandler(db *linq.DB, idGenerator uuid.Generator) *SaveOwnAgentsTalkLimitHandler {
	return &SaveOwnAgentsTalkLimitHandler{db: db, idGenerator: idGenerator}
}

// Handle stores the choice in one statement, so of two at once the later one
// stays. It leaves the person's other settings as they are. The
// database refuses a number that is too small or too large.
func (handler *SaveOwnAgentsTalkLimitHandler) Handle(ctx context.Context, command SaveOwnAgentsTalkLimit) (SaveOwnAgentsTalkLimitResult, error) {
	id, err := newID(handler.idGenerator, "the settings")
	if err != nil {
		return SaveOwnAgentsTalkLimitResult{}, err
	}

	settings := models.NewOwnerSettings(id, command.Owner)
	settings.OwnAgentsTalkLimit = command.Limit

	_, err = handler.db.Source[models.OwnerSettings]().Upsert(ctx, settings,
		func(stored models.OwnerSettings) any { return stored.Owner },
		func(_, incoming models.OwnerSettings) models.OwnerSettings {
			return models.OwnerSettings{OwnAgentsTalkLimit: incoming.OwnAgentsTalkLimit}
		})
	if err != nil {
		return SaveOwnAgentsTalkLimitResult{}, fmt.Errorf("storing the settings: %w", err)
	}

	return SaveOwnAgentsTalkLimitResult{}, nil
}
