package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// stopManaging takes the room from the member who matches. It returns refusal if
// there is none. The caller gives the room to someone else in the same transaction.
func stopManaging(ctx context.Context, transaction *linq.DB, manager linq.Predicate[models.RoomMember], refusal error) error {
	stopped, err := transaction.Source[models.RoomMember]().Where(manager).
		ExecuteUpdate(ctx, func(models.RoomMember) models.RoomMember { return models.RoomMember{Manages: false} })
	if err != nil {
		return fmt.Errorf("taking the room from who managed it: %w", err)
	}

	if stopped == 0 {
		return refusal
	}

	return nil
}

// startManaging gives the room to the member. The database refuses it while someone
// else manages the room.
func startManaging(ctx context.Context, transaction *linq.DB, roomID, memberID uuid.UUID) error {
	started, err := transaction.Source[models.RoomMember]().
		Where(func(member models.RoomMember) bool { return member.ID == memberID && member.RoomID == roomID }).
		ExecuteUpdate(ctx, func(models.RoomMember) models.RoomMember { return models.RoomMember{Manages: true} })
	if err != nil {
		return fmt.Errorf("giving the room to the member: %w", err)
	}

	if started == 0 {
		return models.ErrNoMember
	}

	return nil
}
