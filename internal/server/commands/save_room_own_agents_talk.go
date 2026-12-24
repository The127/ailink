package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// SaveRoomOwnAgentsTalk stores whether a person's AIs reach each other in one room
// without asking the person.
type SaveRoomOwnAgentsTalk struct {
	RoomID  uuid.UUID
	Owner   string
	Allowed bool
}

// SaveRoomOwnAgentsTalkResult is empty.
type SaveRoomOwnAgentsTalkResult struct{}

// SaveRoomOwnAgentsTalkHandler handles SaveRoomOwnAgentsTalk.
type SaveRoomOwnAgentsTalkHandler struct {
	db          *linq.DB
	idGenerator uuid.Generator
}

// NewSaveRoomOwnAgentsTalkHandler returns the handler.
func NewSaveRoomOwnAgentsTalkHandler(db *linq.DB, idGenerator uuid.Generator) *SaveRoomOwnAgentsTalkHandler {
	return &SaveRoomOwnAgentsTalkHandler{db: db, idGenerator: idGenerator}
}

// Handle stores the choice in one statement, so of two at once the later one
// stays. It leaves alone how many messages the AIs sent.
func (handler *SaveRoomOwnAgentsTalkHandler) Handle(ctx context.Context, command SaveRoomOwnAgentsTalk) (SaveRoomOwnAgentsTalkResult, error) {
	id, err := newID(handler.idGenerator, "the choice for the room")
	if err != nil {
		return SaveRoomOwnAgentsTalkResult{}, err
	}

	talk := &models.OwnerRoomTalk{ID: id, RoomID: command.RoomID, Owner: command.Owner, Allowed: &command.Allowed}

	err = inRoomAsMember(ctx, handler.db, command.RoomID, command.Owner, func(ctx context.Context, transaction *linq.DB) error {
		_, err := transaction.Source[models.OwnerRoomTalk]().Upsert(ctx, talk,
			func(stored models.OwnerRoomTalk) any {
				return models.OwnerRoomKey{RoomID: stored.RoomID, Owner: stored.Owner}
			},
			func(_, incoming models.OwnerRoomTalk) models.OwnerRoomTalk {
				return models.OwnerRoomTalk{Allowed: incoming.Allowed}
			})
		if err != nil {
			return fmt.Errorf("storing the choice for the room: %w", err)
		}

		return nil
	})
	if err != nil {
		return SaveRoomOwnAgentsTalkResult{}, err
	}

	return SaveRoomOwnAgentsTalkResult{}, nil
}
