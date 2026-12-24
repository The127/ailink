package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// RemoveAgent takes an AI out of a room. Only its owner can.
type RemoveAgent struct {
	RoomID  uuid.UUID
	AgentID uuid.UUID
	Owner   string
}

// RemoveAgentResult is empty.
type RemoveAgentResult struct{}

// RemoveAgentHandler handles RemoveAgent.
type RemoveAgentHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator

	eraseDeleted func(ctx context.Context) error
}

// NewRemoveAgentHandler returns the handler. eraseDeleted removes from the files
// what the database still keeps of deleted rows.
func NewRemoveAgentHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator, eraseDeleted func(ctx context.Context) error) *RemoveAgentHandler {
	return &RemoveAgentHandler{db: db, clock: clock, idGenerator: idGenerator, eraseDeleted: eraseDeleted}
}

// Handle removes the AI with its session, its private chat and what it wants to do,
// and records that it left, in one save. The AI has a version, so of two callers only one records it.
//
// The database refuses to remove an AI that still has private messages. If one is
// written after the chat was read here, it starts over and removes that one too.
func (handler *RemoveAgentHandler) Handle(ctx context.Context, command RemoveAgent) (RemoveAgentResult, error) {
	hadSecrets, err := handler.remove(ctx, command)
	for errors.Is(err, linq.ErrForeignKeyViolation) && ctx.Err() == nil {
		hadSecrets, err = handler.remove(ctx, command)
	}

	if err != nil {
		return RemoveAgentResult{}, err
	}

	if !hadSecrets {
		return RemoveAgentResult{}, nil
	}

	// The AI is removed now, so a caller who leaves must not stop the rest.
	if err := handler.eraseDeleted(context.WithoutCancel(ctx)); err != nil {
		return RemoveAgentResult{}, fmt.Errorf("%w: %w", models.ErrChatNotErased, err)
	}

	return RemoveAgentResult{}, nil
}

func (handler *RemoveAgentHandler) remove(ctx context.Context, command RemoveAgent) (hadSecrets bool, err error) {
	err = saveWithRetry(ctx, handler.db, "removing the AI", func(session *linq.Session) error {
		if _, err := models.ReadMember(ctx, session, command.RoomID, command.Owner); err != nil {
			return err
		}

		agent, err := readAgentWithSession(ctx, session, models.AgentOfOwner(command.RoomID, command.AgentID, command.Owner))
		if err != nil {
			return err
		}

		if hadSecrets, err = removeAgent(ctx, session, handler.idGenerator, agent, handler.clock.Now().UTC()); err != nil {
			return err
		}

		return nil
	})

	return hadSecrets, err
}

func removePrivateChat(ctx context.Context, session *linq.Session, agentID uuid.UUID) (hadMessages bool, err error) {
	messages, err := session.Source[models.PrivateMessage]().
		Where(func(message models.PrivateMessage) bool { return message.AgentID == agentID }).
		ToList(ctx)
	if err != nil {
		return false, fmt.Errorf("reading the private chat: %w", err)
	}

	for _, message := range messages {
		if err := session.Remove(message); err != nil {
			return false, fmt.Errorf("removing the private chat: %w", err)
		}
	}

	return len(messages) > 0, nil
}

func removePermissionRequests(ctx context.Context, session *linq.Session, sessionID uuid.UUID) (hadRequests bool, err error) {
	requests, err := session.Source[models.PermissionRequest]().
		Where(func(request models.PermissionRequest) bool { return request.SessionID == sessionID }).
		ToList(ctx)
	if err != nil {
		return false, fmt.Errorf("reading the permission requests: %w", err)
	}

	for _, request := range requests {
		if err := session.Remove(request); err != nil {
			return false, fmt.Errorf("removing the permission request: %w", err)
		}
	}

	return len(requests) > 0, nil
}

// removeAgent makes it part of the session's next save that the AI, which was read
// with its session, leaves its room. Its private chat and what it wants to do are
// deleted with it, and hadSecrets says that there was some of it. If a private
// message is written before the save, the database refuses the save. If the session
// asks for a permission or gets an answer, the save is a conflict.
func removeAgent(ctx context.Context, session *linq.Session, idGenerator uuid.Generator, agent *models.Agent, leftAt time.Time) (hadSecrets bool, err error) {
	agentSession, err := sessionOf(agent)
	if err != nil {
		return false, err
	}

	hadPrivateChat, err := removePrivateChat(ctx, session, agent.ID)
	if err != nil {
		return false, err
	}

	hadPermissionRequests, err := removePermissionRequests(ctx, session, agent.SessionID)
	if err != nil {
		return false, err
	}

	if err := session.Remove(agent); err != nil {
		return false, fmt.Errorf("removing the AI: %w", err)
	}

	if err := session.Remove(agentSession); err != nil {
		return false, fmt.Errorf("removing the session: %w", err)
	}

	return hadPrivateChat || hadPermissionRequests, addEvent(session, idGenerator, agent.RoomID, agent.FullName(), models.Left, leftAt)
}
