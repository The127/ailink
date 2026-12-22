package commands

import (
	"ailink/internal/models"
	"context"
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

// Handle moves the read position forward, never back.
func (h *MarkReadHandler) Handle(ctx context.Context, command MarkRead) (MarkReadResult, error) {
	_, err := h.db.Source[models.Agent]().
		Where(func(a models.Agent) bool { return a.ID == command.AgentID && a.LastReadID < command.MessageID }).
		ExecuteUpdate(ctx, func(models.Agent) models.Agent { return models.Agent{LastReadID: command.MessageID} })
	if err != nil {
		return MarkReadResult{}, fmt.Errorf("moving the read position: %w", err)
	}

	return MarkReadResult{}, nil
}
