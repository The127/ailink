package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// RemoveAgent takes an AI out of a room. Only its owner can.
type RemoveAgent struct {
	RoomID  uuid.UUID
	AgentID uuid.UUID
	Owner   string
}

// RemoveAgentResult is empty.
type RemoveAgentResult struct{}

// RemoveAgentHandler handles RemoveAgent.
type RemoveAgentHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
}

// NewRemoveAgentHandler returns the handler.
func NewRemoveAgentHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator) *RemoveAgentHandler {
	return &RemoveAgentHandler{db: db, clock: clock, idGenerator: idGenerator}
}

// Handle removes the AI and records that it left, in one save. The AI has a
// version, so of two callers only one records it.
func (handler *RemoveAgentHandler) Handle(ctx context.Context, command RemoveAgent) (RemoveAgentResult, error) {
	err := saveWithRetry(ctx, handler.db, func(session *linq.Session) error {
		agent, err := session.Source[models.Agent]().
			Where(func(storedAgent models.Agent) bool {
				return storedAgent.ID == command.AgentID && storedAgent.RoomID == command.RoomID && storedAgent.Owner == command.Owner
			}).
			First(ctx)
		if errors.Is(err, linq.ErrNotFound) {
			return models.ErrNoAgent
		}

		if err != nil {
			return fmt.Errorf("reading the AI: %w", err)
		}

		left, err := newEvent(handler.idGenerator, agent.RoomID, agent.FullName(), models.Left, handler.clock.Now().UTC())
		if err != nil {
			return err
		}

		if err := session.Add(left); err != nil {
			return err
		}

		return session.Remove(agent)
	})
	if err != nil {
		return RemoveAgentResult{}, err
	}

	return RemoveAgentResult{}, nil
}
