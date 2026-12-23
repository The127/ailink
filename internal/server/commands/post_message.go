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
	// RepliesTo is the message of the room that this one answers, if it answers one.
	RepliesTo *uuid.UUID
}

// PostMessageResult is the stored message.
type PostMessageResult struct {
	Message models.Message
	// Answered holds, by ID, the message that this one replies to.
	Answered map[uuid.UUID]models.Message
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

// Handle stores the message. Someone may delete the answered message before or
// while this one is posted. The reply is stored all the same, because its author
// would lose what they wrote, and readers see that the other one was deleted.
func (handler *PostMessageHandler) Handle(ctx context.Context, command PostMessage) (PostMessageResult, error) {
	id, err := newID(handler.idGenerator, "the message")
	if err != nil {
		return PostMessageResult{}, err
	}

	message := &models.Message{ID: id, RoomID: command.RoomID, Author: command.Author, Text: command.Text, SentAt: handler.clock.Now().UTC(), RepliesTo: command.RepliesTo}

	answered, err := models.AnsweredMessages(ctx, handler.db.NewSession(), command.RoomID, []models.Message{*message})
	if err != nil {
		return PostMessageResult{}, err
	}

	if err := requireAnswered(*message, answered); err != nil {
		return PostMessageResult{}, err
	}

	err = insertAsPerson(ctx, handler.db, handler.idGenerator, message)
	if errors.Is(err, linq.ErrForeignKeyViolation) {
		return PostMessageResult{}, models.ErrNoRoom
	}

	if err != nil {
		return PostMessageResult{}, fmt.Errorf("storing the message: %w", err)
	}

	return PostMessageResult{Message: *message, Answered: answered}, nil
}
