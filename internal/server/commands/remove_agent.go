package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"
	"time"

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

// Handle removes the AI with its session and records that it left, in one save. The AI has a
// version, so of two callers only one records it.
func (handler *RemoveAgentHandler) Handle(ctx context.Context, command RemoveAgent) (RemoveAgentResult, error) {
	err := saveWithRetry(ctx, handler.db, "removing the AI", func(session *linq.Session) error {
		if _, err := models.ReadMember(ctx, session, command.RoomID, command.Owner); err != nil {
			return err
		}

		agent, err := readAgentWithSession(ctx, session, linq.NewPredicate(func(storedAgent models.Agent) bool {
			return storedAgent.ID == command.AgentID && storedAgent.RoomID == command.RoomID && storedAgent.Owner == command.Owner
		}))
		if err != nil {
			return err
		}

		return removeAgent(session, handler.idGenerator, agent, handler.clock.Now().UTC())
	})
	if err != nil {
		return RemoveAgentResult{}, err
	}

	return RemoveAgentResult{}, nil
}

// removeAgent makes it part of the session's next save that the AI, which was read
// with its session, leaves its room.
func removeAgent(session *linq.Session, idGenerator uuid.Generator, agent *models.Agent, leftAt time.Time) error {
	agentSession, err := sessionOf(agent)
	if err != nil {
		return err
	}

	if err := session.Remove(agent); err != nil {
		return fmt.Errorf("removing the AI: %w", err)
	}

	if err := session.Remove(agentSession); err != nil {
		return fmt.Errorf("removing the session: %w", err)
	}

	return addEvent(session, idGenerator, agent.RoomID, agent.FullName(), models.Left, leftAt)
}
