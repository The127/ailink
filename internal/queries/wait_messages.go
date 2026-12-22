package queries

import (
	"ailink/internal/hub"
	"ailink/internal/models"
	"context"

	"github.com/The127/golinq/linq"
)

// WaitMessages asks for what was said in a room after the message AfterID. If
// there is nothing yet, it waits until there is or until the context is done.
type WaitMessages struct {
	RoomID  int
	AfterID int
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
func (h *WaitMessagesHandler) Handle(ctx context.Context, query WaitMessages) (WaitMessagesResult, error) {
	if err := requireRoom(ctx, h.db, query.RoomID); err != nil {
		return WaitMessagesResult{}, err
	}

	for {
		changed := h.hub.Changed()

		messages, err := h.db.NewSession().Source[models.Message]().AsNoTracking().
			Where(func(m models.Message) bool { return m.RoomID == query.RoomID && m.ID > query.AfterID }).
			OrderBy(func(m models.Message) any { return m.ID }).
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
