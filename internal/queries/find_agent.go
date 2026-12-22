package queries

import (
	"ailink/internal/models"
	"context"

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
func (h *FindAgentHandler) Handle(ctx context.Context, query FindAgent) (FindAgentResult, error) {
	agent, err := findAgent(ctx, h.db, models.HashSecret(query.Token))
	return FindAgentResult{Agent: agent}, err
}

func findAgent(ctx context.Context, db *linq.DB, tokenHash string) (models.Agent, error) {
	found, err := db.Source[models.Agent]().Where(func(a models.Agent) bool { return a.TokenHash == tokenHash }).ToList(ctx)
	if err != nil {
		return models.Agent{}, err
	}

	if len(found) == 0 {
		return models.Agent{}, models.ErrNoAgent
	}

	return found[0], nil
}
