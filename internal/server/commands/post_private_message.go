package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// PostPrivateMessage writes to an AI in private. Only its owner can.
type PostPrivateMessage struct {
	RoomID  uuid.UUID
	AgentID uuid.UUID
	Owner   string
	Text    string
}

// PostPrivateMessageResult is the stored message.
type PostPrivateMessageResult struct {
	Agent   models.Agent
	Message models.PrivateMessage
}

// PostPrivateMessageHandler handles PostPrivateMessage.
type PostPrivateMessageHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
}

// NewPostPrivateMessageHandler returns the handler.
func NewPostPrivateMessageHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator) *PostPrivateMessageHandler {
	return &PostPrivateMessageHandler{db: db, clock: clock, idGenerator: idGenerator}
}

// Handle stores the message. One transaction checks that the person is in the room
// and owns the AI, and stores the message, so neither of the two can be removed in
// between.
func (handler *PostPrivateMessageHandler) Handle(ctx context.Context, command PostPrivateMessage) (PostPrivateMessageResult, error) {
	id, err := newID(handler.idGenerator, "the private message")
	if err != nil {
		return PostPrivateMessageResult{}, err
	}

	var result PostPrivateMessageResult

	err = inRoomAsMember(ctx, handler.db, command.RoomID, command.Owner, func(ctx context.Context, transaction *linq.DB) error {
		agent, err := readOwnAgent(ctx, transaction, command.RoomID, command.AgentID, command.Owner)
		if err != nil {
			return err
		}

		message := &models.PrivateMessage{ID: id, AgentID: agent.ID, Text: command.Text, SentAt: handler.clock.Now().UTC()}
		if err := insert(ctx, transaction, message); err != nil {
			return fmt.Errorf("storing the private message: %w", err)
		}

		result = PostPrivateMessageResult{Agent: agent, Message: *message}

		return nil
	})
	if err != nil {
		return PostPrivateMessageResult{}, err
	}

	return result, nil
}

// readOwnAgent reads the AI if it is in the room and belongs to the person.
func readOwnAgent(ctx context.Context, db *linq.DB, roomID, agentID uuid.UUID, owner string) (models.Agent, error) {
	agent, err := db.NewSession().Source[models.Agent]().AsNoTracking().
		Where(models.AgentOfOwner(roomID, agentID, owner)).
		First(ctx)
	if err != nil {
		return models.Agent{}, models.AgentReadError(err)
	}

	return agent, nil
}
