package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// PostAsAgent appends a message by an AI to its room.
type PostAsAgent struct {
	Agent models.Agent
	Text  string
}

// PostAsAgentResult is the stored message.
type PostAsAgentResult struct {
	Message models.Message
}

// PostAsAgentHandler handles PostAsAgent.
type PostAsAgentHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
}

// NewPostAsAgentHandler returns the handler.
func NewPostAsAgentHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator) *PostAsAgentHandler {
	return &PostAsAgentHandler{db: db, clock: clock, idGenerator: idGenerator}
}

// Handle stores the message. It also counts it on the AI's row, so that the
// save fails if the AI was removed or replaced since it was read.
func (handler *PostAsAgentHandler) Handle(ctx context.Context, command PostAsAgent) (PostAsAgentResult, error) {
	var message *models.Message

	id, err := newID(handler.idGenerator, "the message")
	if err != nil {
		return PostAsAgentResult{}, err
	}

	err = saveWithRetry(ctx, handler.db, "storing the message", func(session *linq.Session) error {
		agent, err := session.Source[models.Agent]().
			Where(models.AgentWithTokenHash(command.Agent.TokenHash)).
			First(ctx)
		if err != nil {
			return models.AgentReadError(err)
		}

		agent.PostCount++
		message = &models.Message{ID: id, RoomID: agent.RoomID, Author: agent.FullName(), Text: command.Text, SentAt: handler.clock.Now().UTC()}

		if err := session.Add(message); err != nil {
			return fmt.Errorf("storing the message: %w", err)
		}

		return nil
	})
	if err != nil {
		return PostAsAgentResult{}, err
	}

	return PostAsAgentResult{Message: *message}, nil
}
