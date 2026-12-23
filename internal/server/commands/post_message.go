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
	db    *linq.DB
	clock clock.Service
	ids   uuid.Generator
}

// NewPostMessageHandler returns the handler.
func NewPostMessageHandler(db *linq.DB, clock clock.Service, ids uuid.Generator) *PostMessageHandler {
	return &PostMessageHandler{db: db, clock: clock, ids: ids}
}

// Handle stores the message.
func (h *PostMessageHandler) Handle(ctx context.Context, command PostMessage) (PostMessageResult, error) {
	id, err := h.ids.NewV7()
	if err != nil {
		return PostMessageResult{}, fmt.Errorf("making an ID for the message: %w", err)
	}

	message := &models.Message{ID: id, RoomID: command.RoomID, Author: command.Author, Text: command.Text, SentAt: h.clock.Now().UTC()}

	err = insertAsPerson(ctx, h.db, h.ids, message)
	if errors.Is(err, linq.ErrForeignKeyViolation) {
		return PostMessageResult{}, models.ErrNoRoom
	}

	if err != nil {
		return PostMessageResult{}, fmt.Errorf("storing the message: %w", err)
	}

	return PostMessageResult{Message: *message}, nil
}
