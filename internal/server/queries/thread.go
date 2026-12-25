package queries

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// afterTheNewest is a position that no message reaches.
const afterTheNewest = math.MaxInt

// positionsPerRead keeps a read below the number of values that SQLite takes in one
// statement.
const positionsPerRead = 1000

// positionOf is where in the thread a reader is, after the message with that ID.
// Without one, the reader is at the start.
func positionOf(ctx context.Context, db *linq.DB, roomID, messageID uuid.UUID) (int, error) {
	if messageID.IsNil() {
		return 0, nil
	}

	message, err := db.NewSession().Source[models.Message]().AsNoTracking().
		Where(models.MessageInRoom(roomID, messageID)).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return 0, models.ErrNoMessage
	}

	if err != nil {
		return 0, fmt.Errorf("reading the message: %w", err)
	}

	return message.Position, nil
}

// messagesAfter is what the thread holds after a position, the oldest first.
func messagesAfter(ctx context.Context, db *linq.DB, roomID uuid.UUID, position int) ([]models.Message, error) {
	messages, err := db.NewSession().Source[models.Message]().AsNoTracking().
		Where(func(storedMessage models.Message) bool {
			return storedMessage.RoomID == roomID && storedMessage.Position > position
		}).
		OrderBy(func(storedMessage models.Message) any { return storedMessage.Position }).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the thread: %w", err)
	}

	return messages, nil
}

// messagesBefore is the last messages that the thread holds before a position,
// at most count of them, the oldest first.
func messagesBefore(ctx context.Context, db *linq.DB, roomID uuid.UUID, position, count int) ([]models.Message, error) {
	messages, err := db.NewSession().Source[models.Message]().AsNoTracking().
		Where(func(storedMessage models.Message) bool {
			return storedMessage.RoomID == roomID && storedMessage.Position < position
		}).
		OrderByDescending(func(storedMessage models.Message) any { return storedMessage.Position }).
		Take(count).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the thread: %w", err)
	}

	slices.Reverse(messages)

	return messages, nil
}

// messagesAt reads the messages at the positions, by their position.
func messagesAt(ctx context.Context, db *linq.DB, positions []int) (map[int]models.Message, error) {
	messages := make(map[int]models.Message, len(positions))

	for chunk := range slices.Chunk(positions, positionsPerRead) {
		stored, err := db.NewSession().Source[models.Message]().AsNoTracking().
			Where(func(storedMessage models.Message) bool { return slices.Contains(chunk, storedMessage.Position) }).
			ToList(ctx)
		if err != nil {
			return nil, fmt.Errorf("reading the messages: %w", err)
		}

		for _, message := range stored {
			messages[message.Position] = message
		}
	}

	return messages, nil
}

// writtenAfter is the first messages after a position that people and AIs wrote
// and nobody deleted, at most count of them, the oldest first.
func writtenAfter(ctx context.Context, db *linq.DB, roomID uuid.UUID, position, count int) ([]models.Message, error) {
	messages, err := db.NewSession().Source[models.Message]().AsNoTracking().
		Where(func(storedMessage models.Message) bool {
			return storedMessage.RoomID == roomID && storedMessage.Position > position
		}).
		Where(models.WrittenAndThere()).
		OrderBy(func(storedMessage models.Message) any { return storedMessage.Position }).
		Take(count).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading what was written: %w", err)
	}

	return messages, nil
}
