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
	Agent     models.Agent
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

// Handle moves the read position forward, never back. It has no effect for a
// session that was removed or replaced. A new session keeps the AI's ID, so only
// the token tells the two apart.
func (handler *MarkReadHandler) Handle(ctx context.Context, command MarkRead) (MarkReadResult, error) {
	err := saveWithRetry(ctx, handler.db, "moving the read position", func(session *linq.Session) error {
		agent, err := session.Source[models.Agent]().
			Where(models.AgentWithTokenHash(command.Agent.TokenHash)).
			First(ctx)
		if errors.Is(err, linq.ErrNotFound) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("reading the AI: %w", err)
		}

		message, err := session.Source[models.Message]().AsNoTracking().
			Where(models.MessageInRoom(agent.RoomID, command.MessageID)).
			First(ctx)
		if errors.Is(err, linq.ErrNotFound) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("reading the message: %w", err)
		}

		agent.LastReadPosition = max(agent.LastReadPosition, message.Position)

		return nil
	})
	if err != nil {
		return MarkReadResult{}, err
	}

	return MarkReadResult{}, nil
}
