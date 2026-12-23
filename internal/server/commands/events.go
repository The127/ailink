package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

func newEvent(idGenerator uuid.Generator, roomID uuid.UUID, author, event string, occurredAt time.Time) (*models.Message, error) {
	id, err := newID(idGenerator, "the event")
	if err != nil {
		return nil, err
	}

	return &models.Message{ID: id, RoomID: roomID, Author: author, SentAt: occurredAt, Event: &event}, nil
}

// addEvent makes the event part of the session's next save.
func addEvent(session *linq.Session, idGenerator uuid.Generator, roomID uuid.UUID, author, event string, occurredAt time.Time) error {
	message, err := newEvent(idGenerator, roomID, author, event, occurredAt)
	if err != nil {
		return err
	}

	if err := session.Add(message); err != nil {
		return fmt.Errorf("storing the event: %w", err)
	}

	return nil
}

// insertAsPerson stores a person's message, and before it, if it is their first
// in the room, that they joined. The database ignores a second join. The same
// transaction reads the owners' settings, so a message either waits or doesn't,
// also if an owner changes theirs at that moment.
//
// What a person writes lets their own AIs go on talking to each other. An
// approval doesn't, because it covers one message. A click on a choice doesn't
// either, or an AI could ask for one easy click to go on for longer.
func insertAsPerson(ctx context.Context, db *linq.DB, idGenerator uuid.Generator, message *models.Message) error {
	joined, err := newEvent(idGenerator, message.RoomID, message.Author, models.Joined, message.SentAt)
	if err != nil {
		return err
	}

	joined.JoiningPerson = &message.Author

	return db.Transaction(ctx, func(ctx context.Context, transaction *linq.DB) error {
		// Its own statement, so that it gets the earlier position.
		_, err := transaction.Source[models.Message]().InsertIgnore(ctx, joined,
			func(storedMessage models.Message) any {
				return models.PersonJoin{RoomID: storedMessage.RoomID, JoiningPerson: storedMessage.JoiningPerson}
			})
		if err != nil {
			return fmt.Errorf("storing the event: %w", err)
		}

		waiting, err := agentsToAskFor(ctx, transaction, *message)
		if err != nil {
			return err
		}

		message.WaitFor(waiting)

		if message.Approves == nil && message.Answers == nil {
			if err := restartOwnAgentsTalk(ctx, transaction, message.RoomID, message.Author); err != nil {
				return err
			}
		}

		return insert(ctx, transaction, message)
	})
}
