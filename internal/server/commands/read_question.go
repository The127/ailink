package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// questionTo names a message, and the AI that its owner says it asks.
type questionTo struct {
	RoomID    uuid.UUID
	MessageID uuid.UUID
	Owner     string
	AgentName string
}

// readQuestion returns the message and the full name of the AI, if that AI is in
// the room and the message waits for its owner. Once a message asks an AI, that
// stays true until the message is deleted, whatever the owner's settings are now.
func readQuestion(ctx context.Context, db *linq.DB, wanted questionTo) (models.Message, string, error) {
	agent, err := db.NewSession().Source[models.Agent]().AsNoTracking().
		Where(models.AgentWithKey(models.AgentKey{RoomID: wanted.RoomID, Owner: wanted.Owner, Name: wanted.AgentName})).
		First(ctx)
	if err != nil {
		return models.Message{}, "", models.AgentReadError(err)
	}

	question, err := db.NewSession().Source[models.Message]().AsNoTracking().
		Where(models.MessageInRoom(wanted.RoomID, wanted.MessageID)).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return models.Message{}, "", models.ErrNoQuestion
	}

	if err != nil {
		return models.Message{}, "", fmt.Errorf("reading the question: %w", err)
	}

	if !question.Asks(agent.FullName()) {
		return models.Message{}, "", models.ErrNoQuestion
	}

	return question, agent.FullName(), nil
}
