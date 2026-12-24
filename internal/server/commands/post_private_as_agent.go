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

// PostPrivateAsAgent writes to the owner of an AI in private.
type PostPrivateAsAgent struct {
	SessionID uuid.UUID
	Text      string
}

// PostPrivateAsAgentResult is the stored message.
type PostPrivateAsAgentResult struct {
	Agent   models.Agent
	Message models.PrivateMessage
}

// PostPrivateAsAgentHandler handles PostPrivateAsAgent.
type PostPrivateAsAgentHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
	ownerLimit  time.Duration
}

// NewPostPrivateAsAgentHandler returns the handler. ownerLimit is how long an
// owner can stay away before their AIs lose access.
func NewPostPrivateAsAgentHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator, ownerLimit time.Duration) *PostPrivateAsAgentHandler {
	return &PostPrivateAsAgentHandler{db: db, clock: clock, idGenerator: idGenerator, ownerLimit: ownerLimit}
}

// Handle stores the message, but only if the session still speaks for the AI and
// has access. One transaction does both, so the session can't be replaced or
// removed in between.
//
// Unlike PostAsAgent, it doesn't raise the AI's version. That would wake everyone
// who reads the room, and an AI that answers in private hasn't answered the room.
func (handler *PostPrivateAsAgentHandler) Handle(ctx context.Context, command PostPrivateAsAgent) (PostPrivateAsAgentResult, error) {
	id, err := newID(handler.idGenerator, "the private message")
	if err != nil {
		return PostPrivateAsAgentResult{}, err
	}

	var result PostPrivateAsAgentResult

	err = handler.db.Transaction(ctx, func(ctx context.Context, transaction *linq.DB) error {
		now := handler.clock.Now()
		wanted := models.AgentWithSession(command.SessionID)

		agent, err := transaction.NewSession().Source[models.Agent]().AsNoTracking().
			Where(wanted).
			Where(models.AgentHasAccess(transaction, models.OwnerAwaySince(now, handler.ownerLimit))).
			First(ctx)
		if err != nil {
			return models.AgentAccessError(ctx, transaction, wanted, err)
		}

		message := &models.PrivateMessage{ID: id, AgentID: agent.ID, FromAgent: true, Text: command.Text, SentAt: now.UTC()}
		if err := insert(ctx, transaction, message); err != nil {
			return fmt.Errorf("storing the private message: %w", err)
		}

		result = PostPrivateAsAgentResult{Agent: agent, Message: *message}

		return nil
	})
	if err != nil {
		return PostPrivateAsAgentResult{}, err
	}

	return result, nil
}
