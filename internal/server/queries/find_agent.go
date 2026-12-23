package queries

import (
	"ailink/internal/server/models"
	"context"
	"errors"

	"github.com/The127/golinq/linq"
)

// FindAgent asks which AI a token belongs to.
type FindAgent struct {
	Token string
}

// FindAgentResult is the AI.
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
	agent, err := findAgent(ctx, handler.db, models.HashSecret(query.Token))
	return FindAgentResult{Agent: agent}, err
}

func findAgent(ctx context.Context, db *linq.DB, tokenHash string) (models.Agent, error) {
	agent, err := db.NewSession().Source[models.Agent]().AsNoTracking().
		Where(func(storedAgent models.Agent) bool { return storedAgent.TokenHash == tokenHash }).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return models.Agent{}, models.ErrNoAgent
	}

	return agent, err
}
