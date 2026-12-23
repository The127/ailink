package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/The127/golinq/linq"
)

// readAgentWithSession reads the AI that is wanted, and its session, to change
// them. The two are read one after the other. If the session is replaced or
// removed in between, that is a conflict, and saveWithRetry starts over.
func readAgentWithSession(ctx context.Context, session *linq.Session, wanted linq.Predicate[models.Agent]) (*models.Agent, error) {
	agent, err := session.Source[models.Agent]().
		Where(wanted).
		Include(func(storedAgent models.Agent) any { return storedAgent.Session }).
		First(ctx)
	if err != nil {
		return nil, models.AgentReadError(err)
	}

	if _, err := sessionOf(agent); err != nil {
		return nil, err
	}

	return agent, nil
}

// sessionOf is the session that was read with the AI.
func sessionOf(agent *models.Agent) (*models.AgentSession, error) {
	if agent.Session.Row == nil {
		return nil, fmt.Errorf("reading the AI's session: %w", linq.ErrConcurrencyConflict)
	}

	return agent.Session.Row, nil
}
