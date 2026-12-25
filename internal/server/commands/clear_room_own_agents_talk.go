package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// ClearRoomOwnAgentsTalk makes the person's choice for every room, whether their
// AIs may talk to each other, count in one room again.
type ClearRoomOwnAgentsTalk struct {
	RoomID uuid.UUID
	Owner  string
}

// ClearRoomOwnAgentsTalkResult is empty.
type ClearRoomOwnAgentsTalkResult struct{}

// ClearRoomOwnAgentsTalkHandler handles ClearRoomOwnAgentsTalk.
type ClearRoomOwnAgentsTalkHandler struct {
	db *linq.DB
}

// NewClearRoomOwnAgentsTalkHandler returns the handler.
func NewClearRoomOwnAgentsTalkHandler(db *linq.DB) *ClearRoomOwnAgentsTalkHandler {
	return &ClearRoomOwnAgentsTalkHandler{db: db}
}

// Handle takes out the choice for the room. If there is none, it does nothing. It
// leaves alone how many messages the AIs sent, so clearing doesn't get them past
// the limit.
func (handler *ClearRoomOwnAgentsTalkHandler) Handle(ctx context.Context, command ClearRoomOwnAgentsTalk) (ClearRoomOwnAgentsTalkResult, error) {
	err := inRoomAsMember(ctx, handler.db, command.RoomID, command.Owner, func(ctx context.Context, transaction *linq.DB) error {
		_, err := transaction.Source[models.OwnerRoomSettings]().
			Where(func(stored models.OwnerRoomSettings) bool {
				return stored.RoomID == command.RoomID && stored.Owner == command.Owner
			}).
			ExecuteUpdate(ctx, func(models.OwnerRoomSettings) models.OwnerRoomSettings {
				return models.OwnerRoomSettings{OwnAgentsTalk: nil}
			})
		if err != nil {
			return fmt.Errorf("clearing the choice for the room: %w", err)
		}

		return nil
	})
	if err != nil {
		return ClearRoomOwnAgentsTalkResult{}, err
	}

	return ClearRoomOwnAgentsTalkResult{}, nil
}
