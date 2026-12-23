package queries

import (
	"ailink/internal/server/models"
	"context"

	"github.com/The127/golinq/linq"
)

// FindAgent asks which AI a token belongs to.
type FindAgent struct {
	Token string
}

// FindAgentResult is the AI with its session.
type FindAgentResult struct {
	Agent models.Agent
}

// FindAgentHandler handles FindAgent.
type FindAgentHandler struct {
	db *linq.DB
}

// NewFindAgentHandler returns the handler.
func NewFindAgentHandler(db *linq.DB) *FindAgentHandler { return &FindAgentHandler{db: db} }

// Handle looks the token up.
func (handler *FindAgentHandler) Handle(ctx context.Context, query FindAgent) (FindAgentResult, error) {
	tokenHash := models.HashSecret(query.Token)

	agent, err := findAgent(ctx, handler.db, linq.NewPredicate(func(storedAgent models.Agent) bool {
		return storedAgent.Session.Row.TokenHash == tokenHash
	}))
	if err != nil {
		return FindAgentResult{}, err
	}

	return FindAgentResult{Agent: agent}, nil
}

// findAgent reads an AI and its session. If the session is replaced or removed
// between the two reads, it doesn't speak for the AI anymore.
func findAgent(ctx context.Context, db *linq.DB, wanted linq.Predicate[models.Agent]) (models.Agent, error) {
	agent, err := db.NewSession().Source[models.Agent]().AsNoTracking().
		Where(wanted).
		Include(func(storedAgent models.Agent) any { return storedAgent.Session }).
		First(ctx)
	if err != nil {
		return models.Agent{}, models.AgentReadError(err)
	}

	if agent.Session.Row == nil {
		return models.Agent{}, models.ErrNoAgent
	}

	return agent, nil
}
