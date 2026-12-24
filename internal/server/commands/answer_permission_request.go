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

// AnswerPermissionRequest allows or denies one tool call of an AI. Only the AI's
// owner can.
type AnswerPermissionRequest struct {
	RequestID uuid.UUID
	Owner     string
	Allow     bool
}

// AnswerPermissionRequestResult is empty.
type AnswerPermissionRequestResult struct{}

// AnswerPermissionRequestHandler handles AnswerPermissionRequest.
type AnswerPermissionRequestHandler struct {
	db           *linq.DB
	clock        clock.Service
	eraseDeleted func(ctx context.Context) error
}

// NewAnswerPermissionRequestHandler returns the handler. eraseDeleted removes
// from the files what the database still keeps of deleted rows.
func NewAnswerPermissionRequestHandler(db *linq.DB, clock clock.Service, eraseDeleted func(ctx context.Context) error) *AnswerPermissionRequestHandler {
	return &AnswerPermissionRequestHandler{db: db, clock: clock, eraseDeleted: eraseDeleted}
}

// Handle stores the verdict and erases what the request was about. The request
// has a version, so of two verdicts only the first counts. The save also raises
// the AI's version. If the session is replaced or removed at the same moment, the
// save fails and the next try finds no request, so nobody is told that a call was
// allowed when its session is gone.
func (handler *AnswerPermissionRequestHandler) Handle(ctx context.Context, command AnswerPermissionRequest) (AnswerPermissionRequestResult, error) {
	err := saveWithRetry(ctx, handler.db, "answering the permission request", func(session *linq.Session) error {
		request, err := session.Source[models.PermissionRequest]().
			Where(models.PermissionRequestOpenAt(handler.clock.Now())).
			Where(func(storedRequest models.PermissionRequest) bool { return storedRequest.ID == command.RequestID }).
			First(ctx)
		if errors.Is(err, linq.ErrNotFound) {
			return models.ErrNoPermissionRequest
		}

		if err != nil {
			return fmt.Errorf("reading the permission request: %w", err)
		}

		sessionID := request.SessionID

		agent, err := session.Source[models.Agent]().
			Where(models.AgentWithSession(sessionID)).
			Where(func(storedAgent models.Agent) bool { return storedAgent.Owner == command.Owner }).
			First(ctx)
		if errors.Is(err, linq.ErrNotFound) {
			return models.ErrNoPermissionRequest
		}

		if err != nil {
			return fmt.Errorf("reading the AI: %w", err)
		}

		if err := request.Answer(command.Allow); err != nil {
			return err
		}

		// This also wakes the session, which waits for news in the AI's room.
		if err := session.RaiseVersion(agent); err != nil {
			return fmt.Errorf("keeping the AI as it was read: %w", err)
		}

		return nil
	})
	if err != nil {
		return AnswerPermissionRequestResult{}, err
	}

	// The verdict counts also if this fails. EraseClosedPermissionRequests tries again.
	_ = handler.eraseDeleted(context.WithoutCancel(ctx))

	return AnswerPermissionRequestResult{}, nil
}
