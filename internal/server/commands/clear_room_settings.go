package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// ClearRoomSettings makes a person's AIs in one room follow what the person
// chose for every room again.
type ClearRoomSettings struct {
	RoomID uuid.UUID
	Owner  string
}

// ClearRoomSettingsResult is empty.
type ClearRoomSettingsResult struct{}

// ClearRoomSettingsHandler handles ClearRoomSettings.
type ClearRoomSettingsHandler struct {
	db *linq.DB
}

// NewClearRoomSettingsHandler returns the handler.
func NewClearRoomSettingsHandler(db *linq.DB) *ClearRoomSettingsHandler {
	return &ClearRoomSettingsHandler{db: db}
}

// Handle takes out the choice for the room. If there is none, it does nothing.
func (handler *ClearRoomSettingsHandler) Handle(ctx context.Context, command ClearRoomSettings) (ClearRoomSettingsResult, error) {
	err := inRoomAsMember(ctx, handler.db, command.RoomID, command.Owner, func(ctx context.Context, transaction *linq.DB) error {
		_, err := transaction.Source[models.OwnerRoomSettings]().
			Where(func(stored models.OwnerRoomSettings) bool {
				return stored.RoomID == command.RoomID && stored.Owner == command.Owner
			}).
			ExecuteUpdate(ctx, func(models.OwnerRoomSettings) models.OwnerRoomSettings {
				return models.OwnerRoomSettings{AnswersEveryone: nil}
			})
		if err != nil {
			return fmt.Errorf("clearing the settings for the room: %w", err)
		}

		return nil
	})
	if err != nil {
		return ClearRoomSettingsResult{}, err
	}

	return ClearRoomSettingsResult{}, nil
}
