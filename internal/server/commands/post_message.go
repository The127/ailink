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

// PostMessage appends a person's message to a room's thread.
type PostMessage struct {
	RoomID uuid.UUID
	Author string
	Text   string
}

// PostMessageResult is the stored message.
type PostMessageResult struct {
	Message models.Message
}

// PostMessageHandler handles PostMessage.
type PostMessageHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
}

// NewPostMessageHandler returns the handler.
func NewPostMessageHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator) *PostMessageHandler {
	return &PostMessageHandler{db: db, clock: clock, idGenerator: idGenerator}
}

// Handle stores the message.
func (handler *PostMessageHandler) Handle(ctx context.Context, command PostMessage) (PostMessageResult, error) {
	id, err := newID(handler.idGenerator, "the message")
	if err != nil {
		return PostMessageResult{}, err
	}

	message := &models.Message{ID: id, RoomID: command.RoomID, Author: command.Author, Text: command.Text, SentAt: handler.clock.Now().UTC()}

	err = insertAsPerson(ctx, handler.db, handler.idGenerator, message)
	if errors.Is(err, linq.ErrForeignKeyViolation) {
		return PostMessageResult{}, models.ErrNoRoom
	}

	if err != nil {
		return PostMessageResult{}, fmt.Errorf("storing the message: %w", err)
	}

	return PostMessageResult{Message: *message}, nil
}
