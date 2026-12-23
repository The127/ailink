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

// PostAsAgent appends a message by an AI to its room.
type PostAsAgent struct {
	SessionID uuid.UUID
	Text      string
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
	ownerLimit  time.Duration
}

// NewPostAsAgentHandler returns the handler. ownerLimit is how long an owner can
// stay away before their AIs lose access.
func NewPostAsAgentHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator, ownerLimit time.Duration) *PostAsAgentHandler {
	return &PostAsAgentHandler{db: db, clock: clock, idGenerator: idGenerator, ownerLimit: ownerLimit}
}

// Handle stores the message, but only if the session still speaks for the AI and
// has access. The token was checked before the text arrived, and a slow sender
// could take days for the text. The
// save raises the AI's version, so it fails if the AI was removed or got a new
// session since it was read. It also notes that the AI has answered what its
// session got. The session has a version too, so a MarkRead in between isn't lost.
func (handler *PostAsAgentHandler) Handle(ctx context.Context, command PostAsAgent) (PostAsAgentResult, error) {
	var message *models.Message

	id, err := newID(handler.idGenerator, "the message")
	if err != nil {
		return PostAsAgentResult{}, err
	}

	err = saveWithRetry(ctx, handler.db, "storing the message", func(session *linq.Session) error {
		wanted := models.AgentWithSession(command.SessionID)

		agent, err := session.Source[models.Agent]().
			Where(wanted).
			Where(models.AgentHasAccess(handler.db, models.OwnerAwaySince(handler.clock.Now(), handler.ownerLimit))).
			Include(func(storedAgent models.Agent) any { return storedAgent.Session }).
			First(ctx)
		if err != nil {
			return models.AgentAccessError(ctx, handler.db, wanted, err)
		}

		agentSession, err := sessionOf(agent)
		if err != nil {
			return err
		}

		agentSession.AnsweredPosition = agentSession.LastReadPosition

		if err := session.RaiseVersion(agent); err != nil {
			return fmt.Errorf("raising the version of the AI: %w", err)
		}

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
