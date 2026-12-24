package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// MarkPrivateReadAsAgent notes that a session has read the private chat of its AI
// up to a message.
type MarkPrivateReadAsAgent struct {
	SessionID uuid.UUID
	MessageID uuid.UUID
}

// MarkPrivateReadAsAgentResult is empty.
type MarkPrivateReadAsAgentResult struct{}

// MarkPrivateReadAsAgentHandler handles MarkPrivateReadAsAgent.
type MarkPrivateReadAsAgentHandler struct {
	db *linq.DB
}

// NewMarkPrivateReadAsAgentHandler returns the handler.
func NewMarkPrivateReadAsAgentHandler(db *linq.DB) *MarkPrivateReadAsAgentHandler {
	return &MarkPrivateReadAsAgentHandler{db: db}
}

// Handle marks what the owner wrote up to the message. The next session gets what
// isn't marked, so a session that was removed or replaced marks nothing.
//
// It raises the version of the session. If another session takes its place at that
// moment, one of the two saves starts over. The new session then gets each message
// either as news or as what was said before, and not neither.
func (handler *MarkPrivateReadAsAgentHandler) Handle(ctx context.Context, command MarkPrivateReadAsAgent) (MarkPrivateReadAsAgentResult, error) {
	err := saveWithRetry(ctx, handler.db, "marking the private messages as read", func(session *linq.Session) error {
		agent, err := readAgentWithSession(ctx, session, models.AgentWithSession(command.SessionID))
		if errors.Is(err, models.ErrNoAgent) {
			return nil
		}

		if err != nil {
			return err
		}

		lastRead, err := session.Source[models.PrivateMessage]().AsNoTracking().
			Where(models.PrivateMessageInChat(agent.ID, command.MessageID)).
			First(ctx)
		if errors.Is(err, linq.ErrNotFound) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("reading the private message: %w", err)
		}

		read, err := session.Source[models.PrivateMessage]().
			Where(func(message models.PrivateMessage) bool {
				return message.AgentID == agent.ID && !message.FromAgent && !message.Received && message.Position <= lastRead.Position
			}).
			ToList(ctx)
		if err != nil {
			return fmt.Errorf("reading the private chat: %w", err)
		}

		if len(read) == 0 {
			return nil
		}

		for _, message := range read {
			message.Received = true
		}

		if err := session.RaiseVersion(agent.Session.Row); err != nil {
			return fmt.Errorf("raising the version of the session: %w", err)
		}

		return nil
	})
	if err != nil {
		return MarkPrivateReadAsAgentResult{}, err
	}

	return MarkPrivateReadAsAgentResult{}, nil
}
