package queries

import (
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"context"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// WaitMessages asks for what was said in a room after the message After. If
// there is nothing yet, it waits until there is or until the context is done.
type WaitMessages struct {
	RoomID uuid.UUID
	After  uuid.UUID
}

// WaitMessagesResult holds the messages, the oldest first.
type WaitMessagesResult struct {
	Messages []models.Message
	// Answered holds, by ID, what Messages reply to.
	Answered map[uuid.UUID]models.Message
}

// WaitMessagesHandler handles WaitMessages.
type WaitMessagesHandler struct {
	db  *linq.DB
	hub *hub.Hub
}

// NewWaitMessagesHandler returns the handler.
func NewWaitMessagesHandler(db *linq.DB, hub *hub.Hub) *WaitMessagesHandler {
	return &WaitMessagesHandler{db: db, hub: hub}
}

// Handle reads the thread, and waits if it has nothing new.
func (handler *WaitMessagesHandler) Handle(ctx context.Context, query WaitMessages) (WaitMessagesResult, error) {
	if err := requireRoom(ctx, handler.db, query.RoomID); err != nil {
		return WaitMessagesResult{}, err
	}

	position, err := positionOf(ctx, handler.db, query.RoomID, query.After)
	if err != nil {
		return WaitMessagesResult{}, err
	}

	return waitUntilFound(ctx, handler.hub, query.RoomID, func() (WaitMessagesResult, bool, error) {
		messages, err := messagesAfter(ctx, handler.db, query.RoomID, position)
		if err != nil {
			return WaitMessagesResult{}, false, err
		}

		answered, err := models.AnsweredMessages(ctx, handler.db.NewSession(), query.RoomID, messages)
		if err != nil {
			return WaitMessagesResult{}, false, err
		}

		return WaitMessagesResult{Messages: messages, Answered: answered}, len(messages) > 0, nil
	})
}
