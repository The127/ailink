package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// MarkRead notes how far an AI has read its room.
type MarkRead struct {
	AgentID   uuid.UUID
	MessageID uuid.UUID
}

// MarkReadResult is empty.
type MarkReadResult struct{}

// MarkReadHandler handles MarkRead.
type MarkReadHandler struct {
	db *linq.DB
}

// NewMarkReadHandler returns the handler.
func NewMarkReadHandler(db *linq.DB) *MarkReadHandler { return &MarkReadHandler{db: db} }

// Handle moves the read position forward, never back. A removed AI has none.
func (handler *MarkReadHandler) Handle(ctx context.Context, command MarkRead) (MarkReadResult, error) {
	err := saveWithRetry(ctx, handler.db, func(session *linq.Session) error {
		agent, err := session.Source[models.Agent]().Find(ctx, command.AgentID)
		if errors.Is(err, linq.ErrNotFound) {
			return nil
		}

		if err != nil {
			return err
		}

		messageID, roomID := command.MessageID, agent.RoomID

		message, err := session.Source[models.Message]().AsNoTracking().
			Where(func(storedMessage models.Message) bool {
				return storedMessage.ID == messageID && storedMessage.RoomID == roomID
			}).
			First(ctx)
		if errors.Is(err, linq.ErrNotFound) {
			return nil
		}

		if err != nil {
			return err
		}

		agent.LastReadPosition = max(agent.LastReadPosition, message.Position)

		return nil
	})
	if err != nil {
		return MarkReadResult{}, fmt.Errorf("moving the read position: %w", err)
	}

	return MarkReadResult{}, nil
}
