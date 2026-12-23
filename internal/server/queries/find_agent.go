package queries

import (
	"ailink/internal/server/models"
	"context"
	"time"

	"github.com/The127/go-clock"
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
	db         *linq.DB
	clock      clock.Service
	ownerLimit time.Duration
}

// NewFindAgentHandler returns the handler. ownerLimit is how long an owner can
// stay away before their AIs lose access.
func NewFindAgentHandler(db *linq.DB, clock clock.Service, ownerLimit time.Duration) *FindAgentHandler {
	return &FindAgentHandler{db: db, clock: clock, ownerLimit: ownerLimit}
}

// Handle looks the token up. It is what lets an AI in on every route.
func (handler *FindAgentHandler) Handle(ctx context.Context, query FindAgent) (FindAgentResult, error) {
	tokenHash := models.HashSecret(query.Token)

	agent, err := findAgent(ctx, handler.db, models.OwnerAwaySince(handler.clock.Now(), handler.ownerLimit), linq.NewPredicate(func(storedAgent models.Agent) bool {
		return storedAgent.Session.Row.TokenHash == tokenHash
	}))
	if err != nil {
		return FindAgentResult{}, err
	}

	return FindAgentResult{Agent: agent}, nil
}

// findAgent reads an AI that has access, and its session. If the session is replaced or removed
// between the two reads, it doesn't speak for the AI anymore.
func findAgent(ctx context.Context, db *linq.DB, awaySince int64, wanted linq.Predicate[models.Agent]) (models.Agent, error) {
	agent, err := db.NewSession().Source[models.Agent]().AsNoTracking().
		Where(wanted).
		Where(models.AgentHasAccess(db, awaySince)).
		Include(func(storedAgent models.Agent) any { return storedAgent.Session }).
		First(ctx)
	if err != nil {
		return models.Agent{}, models.AgentAccessError(ctx, db, wanted, err)
	}

	if agent.Session.Row == nil {
		return models.Agent{}, models.ErrNoAgent
	}

	return agent, nil
}
