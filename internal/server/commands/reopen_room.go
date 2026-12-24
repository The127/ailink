package commands

import (
	"ailink/internal/server/models"
	"context"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// ReopenRoom opens a closed room again.
type ReopenRoom struct {
	RoomID     uuid.UUID
	ReopenedBy string
}

// ReopenRoomResult is the open room.
type ReopenRoomResult struct {
	Room models.Room
}

// ReopenRoomHandler handles ReopenRoom.
type ReopenRoomHandler struct {
	db *linq.DB
}

// NewReopenRoomHandler returns the handler.
func NewReopenRoomHandler(db *linq.DB) *ReopenRoomHandler { return &ReopenRoomHandler{db: db} }

// Handle opens the room. Nothing changes if it is open already.
func (handler *ReopenRoomHandler) Handle(ctx context.Context, command ReopenRoom) (ReopenRoomResult, error) {
	var openRoom models.Room

	err := saveWithRetry(ctx, handler.db, "opening the room again", func(session *linq.Session) error {
		if err := actAsMember(ctx, session, command.RoomID, command.ReopenedBy); err != nil {
			return err
		}

		room, err := readRoom(ctx, session, command.RoomID)
		if err != nil {
			return err
		}

		room.ClosedBy, room.ClosedAt = nil, nil
		openRoom = *room

		return nil
	})
	if err != nil {
		return ReopenRoomResult{}, err
	}

	return ReopenRoomResult{Room: openRoom}, nil
}
