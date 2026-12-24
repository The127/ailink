package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// KeepPermissionRequestOpen notes that a session still waits for the verdict. A
// session that ended doesn't, so its requests close.
type KeepPermissionRequestOpen struct {
	SessionID uuid.UUID
	RequestID uuid.UUID
}

// KeepPermissionRequestOpenResult is empty.
type KeepPermissionRequestOpenResult struct{}

// KeepPermissionRequestOpenHandler handles KeepPermissionRequestOpen.
type KeepPermissionRequestOpenHandler struct {
	db    *linq.DB
	clock clock.Service
}

// NewKeepPermissionRequestOpenHandler returns the handler.
func NewKeepPermissionRequestOpenHandler(db *linq.DB, clock clock.Service) *KeepPermissionRequestOpenHandler {
	return &KeepPermissionRequestOpenHandler{db: db, clock: clock}
}

// Handle changes only the time, in one statement, so it can't undo a verdict that
// comes at the same moment. It doesn't open a closed request again.
func (handler *KeepPermissionRequestOpenHandler) Handle(ctx context.Context, command KeepPermissionRequestOpen) (KeepPermissionRequestOpenResult, error) {
	now := handler.clock.Now()
	heardAt := now.Unix()

	kept, err := handler.db.Source[models.PermissionRequest]().
		Where(models.PermissionRequestOpenAt(now)).
		Where(func(request models.PermissionRequest) bool {
			return request.ID == command.RequestID && request.SessionID == command.SessionID
		}).
		ExecuteUpdate(ctx, func(models.PermissionRequest) models.PermissionRequest {
			return models.PermissionRequest{LastHeardAt: heardAt}
		})
	if err != nil {
		return KeepPermissionRequestOpenResult{}, fmt.Errorf("keeping the permission request open: %w", err)
	}

	if kept == 0 {
		return KeepPermissionRequestOpenResult{}, models.ErrNoPermissionRequest
	}

	return KeepPermissionRequestOpenResult{}, nil
}
