package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// AskPermission shows the owner of an AI what its session wants to do, and lets
// them allow or deny it.
type AskPermission struct {
	SessionID   uuid.UUID
	Tool        string
	Description string
	Arguments   string
	// ArgumentsComplete says that nothing was left out of Arguments.
	ArgumentsComplete bool
}

// AskPermissionResult names the request.
type AskPermissionResult struct {
	RequestID uuid.UUID
}

// AskPermissionHandler handles AskPermission.
type AskPermissionHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
}

// NewAskPermissionHandler returns the handler.
func NewAskPermissionHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator) *AskPermissionHandler {
	return &AskPermissionHandler{db: db, clock: clock, idGenerator: idGenerator}
}

// Handle stores the request. The save raises the AI's version. If the session is
// replaced or the AI removed at the same moment, the next try finds no AI and stores
// nothing. A removal that is slower finds the request and erases it.
func (handler *AskPermissionHandler) Handle(ctx context.Context, command AskPermission) (AskPermissionResult, error) {
	id, err := newID(handler.idGenerator, "the permission request")
	if err != nil {
		return AskPermissionResult{}, err
	}

	now := handler.clock.Now().Unix()

	err = saveWithRetry(ctx, handler.db, "storing the permission request", func(session *linq.Session) error {
		agent, err := session.Source[models.Agent]().Where(models.AgentWithSession(command.SessionID)).First(ctx)
		if err != nil {
			return models.AgentReadError(err)
		}

		if err := session.RaiseVersion(agent); err != nil {
			return fmt.Errorf("keeping the AI as it was read: %w", err)
		}

		err = session.Add(&models.PermissionRequest{
			ID: id, SessionID: command.SessionID, Tool: models.WithHiddenShown(command.Tool), Description: models.WithHiddenShown(command.Description),
			Arguments: models.WithHiddenShownInLines(command.Arguments), ArgumentsComplete: command.ArgumentsComplete, AskedAt: now, LastHeardAt: now,
		})
		if err != nil {
			return fmt.Errorf("storing the permission request: %w", err)
		}

		return nil
	})
	if err != nil {
		return AskPermissionResult{}, err
	}

	return AskPermissionResult{RequestID: id}, nil
}
