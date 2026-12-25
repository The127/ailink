package commands

import (
	"ailink/internal/server/models"
	"context"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// RenameRoom gives a room another name, because its problem turned out to be
// something else.
type RenameRoom struct {
	RoomID uuid.UUID
	// SeenName is the name that the person saw when they chose the new one.
	SeenName  string
	NewName   string
	RenamedBy string
}

// RenameRoomResult is the renamed room.
type RenameRoomResult struct {
	Room models.Room
}

// RenameRoomHandler handles RenameRoom.
type RenameRoomHandler struct {
	db           *linq.DB
	clock        clock.Service
	idGenerator  uuid.Generator
	eraseDeleted func(ctx context.Context) error
}

// NewRenameRoomHandler returns the handler. eraseDeleted removes from the files
// what the database still keeps of the old name.
func NewRenameRoomHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator, eraseDeleted func(ctx context.Context) error) *RenameRoomHandler {
	return &RenameRoomHandler{db: db, clock: clock, idGenerator: idGenerator, eraseDeleted: eraseDeleted}
}

// Handle renames the room and tells the thread, in one save. It is refused if the
// room no longer has the name that the person saw. Every try compares it anew and
// the room has a version, so of two callers at the same time only one renames it.
func (handler *RenameRoomHandler) Handle(ctx context.Context, command RenameRoom) (RenameRoomResult, error) {
	var renamedRoom models.Room

	err := saveWithRetry(ctx, handler.db, "renaming the room", func(session *linq.Session) error {
		if err := actAsMember(ctx, session, command.RoomID, command.RenamedBy); err != nil {
			return err
		}

		room, err := readRoom(ctx, session, command.RoomID)
		if err != nil {
			return err
		}

		if room.Name != command.SeenName {
			return models.ErrRenamedMeanwhile
		}

		if room.Name != command.NewName {
			room.Name = command.NewName

			if err := addEvent(session, handler.idGenerator, room.ID, command.RenamedBy, models.Renamed, handler.clock.Now().UTC()); err != nil {
				return err
			}
		}

		renamedRoom = *room

		return nil
	})
	if err != nil {
		return RenameRoomResult{}, err
	}

	// The room has its new name, also if this fails. The next deletion or restart
	// erases the old one then.
	_ = handler.eraseDeleted(context.WithoutCancel(ctx))

	return RenameRoomResult{Room: renamedRoom}, nil
}
