package commands

import (
	"ailink/internal/hub"
	"ailink/internal/models"
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
)

// RemoveAgent takes an AI out of a room. Only its owner can.
type RemoveAgent struct {
	RoomID  int
	AgentID int
	Owner   string
}

// RemoveAgentResult is empty.
type RemoveAgentResult struct{}

// RemoveAgentHandler handles RemoveAgent.
type RemoveAgentHandler struct {
	db  *linq.DB
	hub *hub.Hub
}

// NewRemoveAgentHandler returns the handler.
func NewRemoveAgentHandler(db *linq.DB, hub *hub.Hub) *RemoveAgentHandler {
	return &RemoveAgentHandler{db: db, hub: hub}
}

// Handle removes the AI and wakes it, so that its session hears of it.
func (h *RemoveAgentHandler) Handle(ctx context.Context, command RemoveAgent) (RemoveAgentResult, error) {
	removed, err := h.db.Source[models.Agent]().
		Where(func(a models.Agent) bool {
			return a.ID == command.AgentID && a.RoomID == command.RoomID && a.Owner == command.Owner
		}).
		ExecuteDelete(ctx)
	if err != nil {
		return RemoveAgentResult{}, fmt.Errorf("removing the AI: %w", err)
	}

	if removed == 0 {
		return RemoveAgentResult{}, models.ErrNoAgent
	}

	h.hub.Announce()

	return RemoveAgentResult{}, nil
}
