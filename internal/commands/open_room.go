package commands

import (
	"ailink/internal/models"
	"context"
	"fmt"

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
}

// NewOpenRoomHandler returns the handler.
func NewOpenRoomHandler(db *linq.DB, clock clock.Service) *OpenRoomHandler {
	return &OpenRoomHandler{db: db, clock: clock}
}

// Handle creates the room.
func (h *OpenRoomHandler) Handle(ctx context.Context, command OpenRoom) (OpenRoomResult, error) {
	room := &models.Room{Name: command.Name, OpenedBy: command.OpenedBy, OpenedAt: h.clock.Now().UTC()}
	if err := insert(ctx, h.db, room); err != nil {
		return OpenRoomResult{}, fmt.Errorf("opening the room: %w", err)
	}

	return OpenRoomResult{Room: *room}, nil
}
