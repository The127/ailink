package queries

import (
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// ListAgents asks for the AIs in a room.
type ListAgents struct {
	RoomID uuid.UUID
}

// Presence is an AI and whether its session is listening.
type Presence struct {
	Agent     models.Agent
	Connected bool
}

// ListAgentsResult holds the AIs.
type ListAgentsResult struct {
	Agents []Presence
}

// ListAgentsHandler handles ListAgents.
type ListAgentsHandler struct {
	db  *linq.DB
	hub *hub.Hub
}

// NewListAgentsHandler returns the handler.
func NewListAgentsHandler(db *linq.DB, hub *hub.Hub) *ListAgentsHandler {
	return &ListAgentsHandler{db: db, hub: hub}
}

// Handle reads the AIs of the room.
func (handler *ListAgentsHandler) Handle(ctx context.Context, query ListAgents) (ListAgentsResult, error) {
	if err := requireRoom(ctx, handler.db, query.RoomID); err != nil {
		return ListAgentsResult{}, err
	}

	agents, err := handler.db.NewSession().Source[models.Agent]().AsNoTracking().
		Where(func(storedAgent models.Agent) bool { return storedAgent.RoomID == query.RoomID }).
		OrderBy(func(storedAgent models.Agent) any { return storedAgent.ID }).
		ToList(ctx)
	if err != nil {
		return ListAgentsResult{}, fmt.Errorf("listing the AIs: %w", err)
	}

	present := make([]Presence, 0, len(agents))
	for _, agent := range agents {
		present = append(present, Presence{Agent: agent, Connected: handler.hub.Connected(agent.SessionID)})
	}

	return ListAgentsResult{Agents: present}, nil
}
