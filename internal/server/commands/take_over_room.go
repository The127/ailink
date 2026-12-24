package commands

import (
	"ailink/internal/server/models"
	"context"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// TakeOverRoom lets a member manage a room whose manager has been away for too long.
type TakeOverRoom struct {
	RoomID uuid.UUID
	Person string
}

// TakeOverRoomResult is empty.
type TakeOverRoomResult struct{}

// TakeOverRoomHandler handles TakeOverRoom.
type TakeOverRoomHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
	ownerLimit  time.Duration
}

// NewTakeOverRoomHandler returns the handler. ownerLimit is how long someone can
// stay away before their AIs lose access and others can take over their rooms.
func NewTakeOverRoomHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator, ownerLimit time.Duration) *TakeOverRoomHandler {
	return &TakeOverRoomHandler{db: db, clock: clock, idGenerator: idGenerator, ownerLimit: ownerLimit}
}

// Handle passes the room on and tells the thread, in one transaction. The statement
// that takes the room away also checks the last use, so a manager who comes back
// before it keeps the room. The API stores a use with every request of a person, so
// of two who take the room over at once, the second finds one who isn't away.
func (handler *TakeOverRoomHandler) Handle(ctx context.Context, command TakeOverRoom) (TakeOverRoomResult, error) {
	now := handler.clock.Now()

	err := inRoomAsMember(ctx, handler.db, command.RoomID, command.Person, func(ctx context.Context, transaction *linq.DB) error {
		managerAway := models.ManagerAway(transaction, command.RoomID, models.OwnerAwaySince(now, handler.ownerLimit))
		if err := stopManaging(ctx, transaction, managerAway, models.ErrManagerNotAway); err != nil {
			return err
		}

		member, err := models.ReadMember(ctx, transaction.NewSession(), command.RoomID, command.Person)
		if err != nil {
			return err
		}

		if err := startManaging(ctx, transaction, command.RoomID, member.ID); err != nil {
			return err
		}

		_, err = insertEvent(ctx, transaction, handler.idGenerator, command.RoomID, command.Person, models.TookOver, now.UTC())

		return err
	})
	if err != nil {
		return TakeOverRoomResult{}, err
	}

	return TakeOverRoomResult{}, nil
}
