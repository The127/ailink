package queries

import (
	"ailink/internal/server/models"
	"context"
	"fmt"
	"slices"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// ReadPrivateHistory asks for the last messages of an AI's private chat before the
// message Before, or for the newest ones if that is uuid.Nil. It doesn't wait.
// Only the owner can ask.
type ReadPrivateHistory struct {
	RoomID  uuid.UUID
	AgentID uuid.UUID
	Owner   string
	Before  uuid.UUID
}

// ReadPrivateHistoryResult holds the messages, the oldest first.
type ReadPrivateHistoryResult struct {
	Agent    models.Agent
	Messages []models.PrivateMessage
	// HasOlder says whether the chat has messages before these.
	HasOlder bool
}

// ReadPrivateHistoryHandler handles ReadPrivateHistory.
type ReadPrivateHistoryHandler struct {
	db *linq.DB
}

// NewReadPrivateHistoryHandler returns the handler.
func NewReadPrivateHistoryHandler(db *linq.DB) *ReadPrivateHistoryHandler {
	return &ReadPrivateHistoryHandler{db: db}
}

// Handle reads one part of the chat.
func (handler *ReadPrivateHistoryHandler) Handle(ctx context.Context, query ReadPrivateHistory) (ReadPrivateHistoryResult, error) {
	var result ReadPrivateHistoryResult

	err := readAsOwner(ctx, handler.db, query.RoomID, query.AgentID, query.Owner, func(ctx context.Context, transaction *linq.DB, agent models.Agent) error {
		var err error

		position := afterTheNewest

		if !query.Before.IsNil() {
			if position, err = privatePositionOf(ctx, transaction, agent.ID, query.Before); err != nil {
				return err
			}
		}

		result.Agent = agent

		// The one more only tells whether there is anything older.
		result.Messages, err = transaction.NewSession().Source[models.PrivateMessage]().AsNoTracking().
			Where(func(message models.PrivateMessage) bool {
				return message.AgentID == agent.ID && message.Position < position
			}).
			OrderByDescending(func(message models.PrivateMessage) any { return message.Position }).
			Take(historyPage + 1).
			ToList(ctx)
		if err != nil {
			return fmt.Errorf("reading the private chat: %w", err)
		}

		return nil
	})
	if err != nil {
		return ReadPrivateHistoryResult{}, err
	}

	slices.Reverse(result.Messages)

	if len(result.Messages) > historyPage {
		result.Messages, result.HasOlder = result.Messages[1:], true
	}

	return result, nil
}
