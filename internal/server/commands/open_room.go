package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// OpenRoom creates a room.
type OpenRoom struct {
	Name     string
	OpenedBy string
}

// OpenRoomResult is the new room.
type OpenRoomResult struct {
	Room models.Room
}

// OpenRoomHandler handles OpenRoom.
type OpenRoomHandler struct {
	db    *linq.DB
	clock clock.Service
	ids   uuid.Generator
}

// NewOpenRoomHandler returns the handler.
func NewOpenRoomHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator) *OpenRoomHandler {
	return &OpenRoomHandler{db: db, clock: clock, ids: idGenerator}
}

// Handle creates the room.
func (handler *OpenRoomHandler) Handle(ctx context.Context, command OpenRoom) (OpenRoomResult, error) {
	id, err := handler.ids.NewV7()
	if err != nil {
		return OpenRoomResult{}, fmt.Errorf("making an ID for the room: %w", err)
	}

	room := &models.Room{ID: id, Name: command.Name, OpenedBy: command.OpenedBy, OpenedAt: handler.clock.Now().UTC()}
	if err := insert(ctx, handler.db, room); err != nil {
		return OpenRoomResult{}, fmt.Errorf("opening the room: %w", err)
	}

	return OpenRoomResult{Room: *room}, nil
}
