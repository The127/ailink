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

	for {
		changed := handler.hub.Changed()

		messages, err := handler.db.NewSession().Source[models.Message]().AsNoTracking().
			Where(func(message models.Message) bool {
				return message.RoomID == query.RoomID && message.Position > position
			}).
			OrderBy(func(message models.Message) any { return message.Position }).
			ToList(ctx)
		if err != nil || len(messages) > 0 {
			return WaitMessagesResult{Messages: messages}, err
		}

		select {
		case <-changed:
		case <-ctx.Done():
			return WaitMessagesResult{}, ctx.Err()
		}
	}
}
