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

	return &models.Message{ID: id, Kind: models.EventEntry, RoomID: roomID, Author: author, SentAt: occurredAt, Event: &event}, nil
}

// insertEvent stores the event right away, for work in a transaction, and returns it.
func insertEvent(ctx context.Context, transaction *linq.DB, idGenerator uuid.Generator, roomID uuid.UUID, author, event string, occurredAt time.Time) (*models.Message, error) {
	message, err := newEvent(idGenerator, roomID, author, event, occurredAt)
	if err != nil {
		return nil, err
	}

	if err := insert(ctx, transaction, message); err != nil {
		return nil, fmt.Errorf("storing the event: %w", err)
	}

	return message, nil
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

// insertAsPerson stores a person's message. The same transaction reads the owners'
// settings, so a message either waits or doesn't, also if an owner changes theirs
// at that moment.
//
// What a person writes lets their own AIs go on talking to each other. An
// approval doesn't, because it covers one message. A click on a choice doesn't
// either, or an AI could ask for one easy click to go on for longer.
func insertAsPerson(ctx context.Context, transaction *linq.DB, message *models.Message) error {
	waiting, err := agentsToAskFor(ctx, transaction, *message)
	if err != nil {
		return err
	}

	message.WaitFor(waiting)

	if message.Kind == models.WrittenEntry {
		if err := restartOwnAgentsTalk(ctx, transaction, message.RoomID, message.Author); err != nil {
			return err
		}
	}

	return insert(ctx, transaction, message)
}
