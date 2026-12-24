package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// HandOverRoom lets another member manage a room instead of whoever does it now.
type HandOverRoom struct {
	RoomID uuid.UUID
	// MemberID is who manages the room from now on.
	MemberID     uuid.UUID
	HandedOverBy string
}

// HandOverRoomResult is empty.
type HandOverRoomResult struct{}

// HandOverRoomHandler handles HandOverRoom.
type HandOverRoomHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
}

// NewHandOverRoomHandler returns the handler.
func NewHandOverRoomHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator) *HandOverRoomHandler {
	return &HandOverRoomHandler{db: db, clock: clock, idGenerator: idGenerator}
}

// Handle passes the room on and tells the thread, in one transaction. Of two
// handovers at once, the second finds that the caller doesn't manage the room
// anymore. If the other member leaves first, the room stays with the caller. If they
// leave at the same moment but later, RemoveMember finds that they manage the room.
func (handler *HandOverRoomHandler) Handle(ctx context.Context, command HandOverRoom) (HandOverRoomResult, error) {
	err := inRoomAsMember(ctx, handler.db, command.RoomID, command.HandedOverBy, func(ctx context.Context, transaction *linq.DB) error {
		callerManages := linq.NewPredicate(func(member models.RoomMember) bool {
			return member.RoomID == command.RoomID && member.Person == command.HandedOverBy && member.Manages
		})
		if err := stopManaging(ctx, transaction, callerManages, models.ErrNotYourRoom); err != nil {
			return err
		}

		if err := startManaging(ctx, transaction, command.RoomID, command.MemberID); err != nil {
			return err
		}

		return handler.tellThread(ctx, transaction, command)
	})
	if err != nil {
		return HandOverRoomResult{}, err
	}

	return HandOverRoomResult{}, nil
}

func (handler *HandOverRoomHandler) tellThread(ctx context.Context, transaction *linq.DB, command HandOverRoom) error {
	manager, err := transaction.NewSession().Source[models.RoomMember]().AsNoTracking().
		Where(func(member models.RoomMember) bool { return member.ID == command.MemberID }).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return models.ErrNoMember
	}

	if err != nil {
		return fmt.Errorf("reading who manages the room now: %w", err)
	}

	// Whoever hands the room to themselves changes nothing.
	if manager.Person == command.HandedOverBy {
		return nil
	}

	_, err = insertEvent(ctx, transaction, handler.idGenerator, command.RoomID, manager.Person, models.Manages, handler.clock.Now().UTC())

	return err
}
