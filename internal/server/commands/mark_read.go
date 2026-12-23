package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// MarkRead notes how far a session has read its room.
type MarkRead struct {
	SessionID uuid.UUID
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

// Handle moves the read position forward, never back. A session that was removed
// or replaced has none.
func (handler *MarkReadHandler) Handle(ctx context.Context, command MarkRead) (MarkReadResult, error) {
	err := saveWithRetry(ctx, handler.db, "moving the read position", func(session *linq.Session) error {
		agent, err := readAgentWithSession(ctx, session, models.AgentWithSession(command.SessionID))
		if errors.Is(err, models.ErrNoAgent) {
			return nil
		}

		if err != nil {
			return err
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

		agentSession := agent.Session.Row
		agentSession.LastReadPosition = max(agentSession.LastReadPosition, message.Position)

		return nil
	})
	if err != nil {
		return MarkReadResult{}, err
	}

	return MarkReadResult{}, nil
}
