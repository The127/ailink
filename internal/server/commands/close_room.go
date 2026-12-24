package commands

import (
	"ailink/internal/server/models"
	"context"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// CloseRoom sorts a room away, because its problem is solved. Everyone in it
// can still read and write in it.
type CloseRoom struct {
	RoomID   uuid.UUID
	ClosedBy string
}

// CloseRoomResult is the closed room.
type CloseRoomResult struct {
	Room models.Room
}

// CloseRoomHandler handles CloseRoom.
type CloseRoomHandler struct {
	db    *linq.DB
	clock clock.Service
}

// NewCloseRoomHandler returns the handler.
func NewCloseRoomHandler(db *linq.DB, clock clock.Service) *CloseRoomHandler {
	return &CloseRoomHandler{db: db, clock: clock}
}

// Handle closes the room. A closed room keeps who closed it first and when. The
// room has a version, so that also holds for two callers at the same time.
func (handler *CloseRoomHandler) Handle(ctx context.Context, command CloseRoom) (CloseRoomResult, error) {
	var closedRoom models.Room

	err := saveWithRetry(ctx, handler.db, "closing the room", func(session *linq.Session) error {
		if err := actAsMember(ctx, session, command.RoomID, command.ClosedBy); err != nil {
			return err
		}

		room, err := readRoom(ctx, session, command.RoomID)
		if err != nil {
			return err
		}

		if room.ClosedAt == nil {
			closedAt := handler.clock.Now().UTC()
			room.ClosedBy, room.ClosedAt = &command.ClosedBy, &closedAt
		}

		closedRoom = *room

		return nil
	})
	if err != nil {
		return CloseRoomResult{}, err
	}

	return CloseRoomResult{Room: closedRoom}, nil
}
