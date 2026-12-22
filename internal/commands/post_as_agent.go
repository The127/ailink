package commands

import (
	"ailink/internal/hub"
	"ailink/internal/models"
	"context"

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
	hub   *hub.Hub
}

// NewPostAsAgentHandler returns the handler.
func NewPostAsAgentHandler(db *linq.DB, clock clock.Service, hub *hub.Hub) *PostAsAgentHandler {
	return &PostAsAgentHandler{db: db, clock: clock, hub: hub}
}

// Handle stores the message. It looks for the AI in the same transaction, so
// that a removed one can't slip a message in.
func (h *PostAsAgentHandler) Handle(ctx context.Context, command PostAsAgent) (PostAsAgentResult, error) {
	agent := command.Agent
	message := &models.Message{RoomID: agent.RoomID, Author: agent.FullName(), Text: command.Text, SentAt: h.clock.Now().UTC()}

	err := h.db.Transaction(ctx, func(ctx context.Context, tx *linq.DB) error {
		found, err := tx.Source[models.Agent]().Where(func(a models.Agent) bool { return a.TokenHash == agent.TokenHash }).ToList(ctx)
		if err != nil {
			return err
		}

		if len(found) == 0 {
			return models.ErrNoAgent
		}

		return insert(ctx, tx, message)
	})
	if err != nil {
		return PostAsAgentResult{}, err
	}

	h.hub.Announce()

	return PostAsAgentResult{Message: *message}, nil
}
