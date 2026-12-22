// Package queries reads what is stored, one handler in each file.
package queries

import (
	"ailink/internal/models"
	"context"
	"errors"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

func requireRoom(ctx context.Context, db *linq.DB, roomID uuid.UUID) error {
	found, err := db.NewSession().Source[models.Room]().AsNoTracking().
		Where(func(r models.Room) bool { return r.ID == roomID }).
		Exists(ctx)
	if err == nil && !found {
		return models.ErrNoRoom
	}

	return err
}

// positionOf is where in the thread a reader is, after the message with that ID.
// Without one, the reader is at the start.
func positionOf(ctx context.Context, db *linq.DB, roomID, messageID uuid.UUID) (int, error) {
	if messageID.IsNil() {
		return 0, nil
	}

	message, err := db.NewSession().Source[models.Message]().AsNoTracking().
		Where(func(m models.Message) bool { return m.ID == messageID && m.RoomID == roomID }).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return 0, models.ErrNoMessage
	}

	return message.Position, err
}
