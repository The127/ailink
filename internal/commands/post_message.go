package commands

import (
	"ailink/internal/hub"
	"ailink/internal/models"
	"context"
	"errors"
	"fmt"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// PostMessage appends a person's message to a room's thread.
type PostMessage struct {
	RoomID int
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
	hub   *hub.Hub
}

// NewPostMessageHandler returns the handler.
func NewPostMessageHandler(db *linq.DB, clock clock.Service, hub *hub.Hub) *PostMessageHandler {
	return &PostMessageHandler{db: db, clock: clock, hub: hub}
}

// Handle stores the message and wakes the readers.
func (h *PostMessageHandler) Handle(ctx context.Context, command PostMessage) (PostMessageResult, error) {
	message := &models.Message{RoomID: command.RoomID, Author: command.Author, Text: command.Text, SentAt: h.clock.Now().UTC()}

	err := insert(ctx, h.db, message)
	if errors.Is(err, linq.ErrForeignKeyViolation) {
		return PostMessageResult{}, models.ErrNoRoom
	}

	if err != nil {
		return PostMessageResult{}, fmt.Errorf("storing the message: %w", err)
	}

	h.hub.Announce()

	return PostMessageResult{Message: *message}, nil
}
