package queries

import (
	"ailink/internal/server/models"
	"context"
	"errors"

	"github.com/The127/golinq/linq"
	"github.com/gofrs/uuid/v5"
)

// positionOf is where in the thread a reader is, after the message with that ID.
// Without one, the reader is at the start.
func positionOf(ctx context.Context, db *linq.DB, roomID, messageID uuid.UUID) (int, error) {
	if messageID.IsNil() {
		return 0, nil
	}

	message, err := db.NewSession().Source[models.Message]().AsNoTracking().
		Where(func(storedMessage models.Message) bool {
			return storedMessage.ID == messageID && storedMessage.RoomID == roomID
		}).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return 0, models.ErrNoMessage
	}

	return message.Position, err
}
