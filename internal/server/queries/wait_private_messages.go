package queries

import (
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// WaitPrivateMessages asks for what an AI and its owner said in private after the
// message After. If there is nothing yet, it waits until there is or until the
// context is done. Only the owner can ask.
type WaitPrivateMessages struct {
	RoomID  uuid.UUID
	AgentID uuid.UUID
	Owner   string
	After   uuid.UUID
}

// WaitPrivateMessagesResult holds the messages, the oldest first.
type WaitPrivateMessagesResult struct {
	Agent    models.Agent
	Messages []models.PrivateMessage
}

// WaitPrivateMessagesHandler handles WaitPrivateMessages.
type WaitPrivateMessagesHandler struct {
	db  *linq.DB
	hub *hub.Hub
}

// NewWaitPrivateMessagesHandler returns the handler.
func NewWaitPrivateMessagesHandler(db *linq.DB, hub *hub.Hub) *WaitPrivateMessagesHandler {
	return &WaitPrivateMessagesHandler{db: db, hub: hub}
}

// Handle reads the chat, and waits if it has nothing new.
func (handler *WaitPrivateMessagesHandler) Handle(ctx context.Context, query WaitPrivateMessages) (WaitPrivateMessagesResult, error) {
	return waitUntilFound(ctx, handler.hub, query.AgentID, func() (WaitPrivateMessagesResult, bool, error) {
		var result WaitPrivateMessagesResult

		// Every round, because the AI may be removed while its owner waits, also when
		// the owner leaves the room or is removed from it.
		err := readAsOwner(ctx, handler.db, query.RoomID, query.AgentID, query.Owner, func(ctx context.Context, transaction *linq.DB, agent models.Agent) error {
			var err error

			position := 0
			if !query.After.IsNil() {
				if position, err = privatePositionOf(ctx, transaction, agent.ID, query.After); err != nil {
					return err
				}
			}

			result.Agent = agent

			result.Messages, err = transaction.NewSession().Source[models.PrivateMessage]().AsNoTracking().
				Where(func(message models.PrivateMessage) bool {
					return message.AgentID == agent.ID && message.Position > position
				}).
				OrderBy(func(message models.PrivateMessage) any { return message.Position }).
				ToList(ctx)
			if err != nil {
				return fmt.Errorf("reading the private chat: %w", err)
			}

			return nil
		})
		if err != nil {
			return WaitPrivateMessagesResult{}, false, err
		}

		return result, len(result.Messages) > 0, nil
	})
}
