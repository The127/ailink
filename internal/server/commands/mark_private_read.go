package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// MarkPrivateRead notes that the owner of an AI has read their private chat up to
// a message. MarkPrivateReadAsAgent does it for the AI.
type MarkPrivateRead struct {
	RoomID    uuid.UUID
	AgentID   uuid.UUID
	Owner     string
	MessageID uuid.UUID
}

// MarkPrivateReadResult is empty.
type MarkPrivateReadResult struct{}

// MarkPrivateReadHandler handles MarkPrivateRead.
type MarkPrivateReadHandler struct {
	db *linq.DB
}

// NewMarkPrivateReadHandler returns the handler.
func NewMarkPrivateReadHandler(db *linq.DB) *MarkPrivateReadHandler {
	return &MarkPrivateReadHandler{db: db}
}

// Handle marks what the AI wrote up to the message, for the owner while they are in
// the room. Nothing makes a message unread again, so it doesn't matter which of two
// tabs is first.
func (handler *MarkPrivateReadHandler) Handle(ctx context.Context, command MarkPrivateRead) (MarkPrivateReadResult, error) {
	err := inRoomAsMember(ctx, handler.db, command.RoomID, command.Owner, func(ctx context.Context, transaction *linq.DB) error {
		agent, err := readOwnAgent(ctx, transaction, command.RoomID, command.AgentID, command.Owner)
		if err != nil {
			return err
		}

		lastRead, err := transaction.NewSession().Source[models.PrivateMessage]().AsNoTracking().
			Where(models.PrivateMessageInChat(agent.ID, command.MessageID)).
			First(ctx)
		if errors.Is(err, linq.ErrNotFound) {
			return models.ErrNoMessage
		}

		if err != nil {
			return fmt.Errorf("reading the private message: %w", err)
		}

		_, err = transaction.Source[models.PrivateMessage]().
			Where(func(message models.PrivateMessage) bool {
				return message.AgentID == agent.ID && message.FromAgent && !message.Received && message.Position <= lastRead.Position
			}).
			ExecuteUpdate(ctx, func(models.PrivateMessage) models.PrivateMessage { return models.PrivateMessage{Received: true} })
		if err != nil {
			return fmt.Errorf("marking the private messages as read: %w", err)
		}

		return nil
	})
	if err != nil {
		return MarkPrivateReadResult{}, err
	}

	return MarkPrivateReadResult{}, nil
}
