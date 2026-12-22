package commands

import (
	"ailink/internal/models"
	"context"
	"errors"
	"fmt"

	"github.com/The127/golinq/linq"
)

// MarkRead notes how far an AI has read its room.
type MarkRead struct {
	AgentID   int
	MessageID int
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
func (h *MarkReadHandler) Handle(ctx context.Context, command MarkRead) (MarkReadResult, error) {
	err := saveWithRetry(ctx, h.db, func(session *linq.Session) error {
		agent, err := session.Source[models.Agent]().Find(ctx, command.AgentID)
		if errors.Is(err, linq.ErrNotFound) {
			return nil
		}

		if err != nil {
			return err
		}

		agent.LastReadID = max(agent.LastReadID, command.MessageID)

		return nil
	})
	if err != nil {
		return MarkReadResult{}, fmt.Errorf("moving the read position: %w", err)
	}

	return MarkReadResult{}, nil
}
