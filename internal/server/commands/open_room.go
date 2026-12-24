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
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
}

// NewOpenRoomHandler returns the handler.
func NewOpenRoomHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator) *OpenRoomHandler {
	return &OpenRoomHandler{db: db, clock: clock, idGenerator: idGenerator}
}

// Handle creates the room with whoever opens it as its first member, who manages
// it, in one save.
func (handler *OpenRoomHandler) Handle(ctx context.Context, command OpenRoom) (OpenRoomResult, error) {
	id, err := newID(handler.idGenerator, "the room")
	if err != nil {
		return OpenRoomResult{}, err
	}

	memberID, err := newID(handler.idGenerator, "the member")
	if err != nil {
		return OpenRoomResult{}, err
	}

	session := handler.db.NewSession()

	room := &models.Room{ID: id, Name: command.Name, OpenedBy: command.OpenedBy, OpenedAt: handler.clock.Now().UTC()}
	if err := session.Add(room); err != nil {
		return OpenRoomResult{}, fmt.Errorf("opening the room: %w", err)
	}

	if err := session.Add(&models.RoomMember{ID: memberID, RoomID: id, Person: command.OpenedBy, Manages: true}); err != nil {
		return OpenRoomResult{}, fmt.Errorf("storing the member: %w", err)
	}

	if err := addEvent(session, handler.idGenerator, id, command.OpenedBy, models.Joined, room.OpenedAt); err != nil {
		return OpenRoomResult{}, err
	}

	if err := session.SaveChanges(ctx); err != nil {
		return OpenRoomResult{}, fmt.Errorf("opening the room: %w", err)
	}

	return OpenRoomResult{Room: *room}, nil
}
