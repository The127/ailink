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
	db    *linq.DB
	clock clock.Service
	ids   uuid.Generator
}

// NewPostAsAgentHandler returns the handler.
func NewPostAsAgentHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator) *PostAsAgentHandler {
	return &PostAsAgentHandler{db: db, clock: clock, ids: idGenerator}
}

// Handle stores the message. It also counts it on the AI's row, so that the
// save fails if the AI was removed or replaced since it was read.
func (handler *PostAsAgentHandler) Handle(ctx context.Context, command PostAsAgent) (PostAsAgentResult, error) {
	var message *models.Message

	id, err := handler.ids.NewV7()
	if err != nil {
		return PostAsAgentResult{}, fmt.Errorf("making an ID for the message: %w", err)
	}

	err = saveWithRetry(ctx, handler.db, func(session *linq.Session) error {
		agent, err := session.Source[models.Agent]().
			Where(func(storedAgent models.Agent) bool { return storedAgent.TokenHash == command.Agent.TokenHash }).
			First(ctx)
		if errors.Is(err, linq.ErrNotFound) {
			return models.ErrNoAgent
		}

		if err != nil {
			return fmt.Errorf("reading the AI: %w", err)
		}

		agent.PostCount++
		message = &models.Message{ID: id, RoomID: agent.RoomID, Author: agent.FullName(), Text: command.Text, SentAt: handler.clock.Now().UTC()}

		return session.Add(message)
	})
	if err != nil {
		return PostAsAgentResult{}, err
	}

	return PostAsAgentResult{Message: *message}, nil
}
