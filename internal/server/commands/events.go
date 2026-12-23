package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

func newEvent(ids uuid.Generator, roomID uuid.UUID, author, event string, at time.Time) (*models.Message, error) {
	id, err := ids.NewV7()
	if err != nil {
		return nil, fmt.Errorf("making an ID for the event: %w", err)
	}

	return &models.Message{ID: id, RoomID: roomID, Author: author, SentAt: at, Event: &event}, nil
}

// insertAsPerson stores a person's message, and before it, if it is their first
// in the room, that they joined. The database ignores a second join.
func insertAsPerson(ctx context.Context, db *linq.DB, ids uuid.Generator, message *models.Message) error {
	joined, err := newEvent(ids, message.RoomID, message.Author, models.Joined, message.SentAt)
	if err != nil {
		return err
	}

	joined.JoiningPerson = &message.Author

	return db.Transaction(ctx, func(ctx context.Context, tx *linq.DB) error {
		// Its own statement, so that it gets the earlier position.
		_, err := tx.Source[models.Message]().InsertIgnore(ctx, joined,
			func(m models.Message) any {
				return models.PersonJoin{RoomID: m.RoomID, JoiningPerson: m.JoiningPerson}
			})
		if err != nil {
			return err
		}

		return insert(ctx, tx, message)
	})
}
