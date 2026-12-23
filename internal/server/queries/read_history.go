package queries

import (
	"ailink/internal/server/models"
	"context"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// historyPage is how many messages one ReadHistory returns at most.
const historyPage = 100

// ReadHistory asks for the last messages before the message Before, or for the
// newest ones if that is uuid.Nil. It doesn't wait.
type ReadHistory struct {
	RoomID uuid.UUID
	Before uuid.UUID
}

// ReadHistoryResult holds the messages, the oldest first.
type ReadHistoryResult struct {
	Messages []models.Message
	// HasOlder says whether the room has messages before these.
	HasOlder bool
}

// ReadHistoryHandler handles ReadHistory.
type ReadHistoryHandler struct {
	db *linq.DB
}

// NewReadHistoryHandler returns the handler.
func NewReadHistoryHandler(db *linq.DB) *ReadHistoryHandler {
	return &ReadHistoryHandler{db: db}
}

// Handle reads one part of the thread.
func (handler *ReadHistoryHandler) Handle(ctx context.Context, query ReadHistory) (ReadHistoryResult, error) {
	if err := requireRoom(ctx, handler.db, query.RoomID); err != nil {
		return ReadHistoryResult{}, err
	}

	position := afterTheNewest

	if !query.Before.IsNil() {
		var err error

		position, err = positionOf(ctx, handler.db, query.RoomID, query.Before)
		if err != nil {
			return ReadHistoryResult{}, err
		}
	}

	// The one more only tells whether there is anything older.
	messages, err := messagesBefore(ctx, handler.db, query.RoomID, position, historyPage+1)
	if err != nil {
		return ReadHistoryResult{}, err
	}

	if len(messages) > historyPage {
		return ReadHistoryResult{Messages: messages[1:], HasOlder: true}, nil
	}

	return ReadHistoryResult{Messages: messages}, nil
}
