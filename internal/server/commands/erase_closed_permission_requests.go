package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"
	"sync/atomic"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// EraseClosedPermissionRequests erases the requests that nobody can answer
// anymore. The server sends it regularly, because a request also closes when
// time passes or its session goes away.
type EraseClosedPermissionRequests struct{}

// EraseClosedPermissionRequestsResult is empty.
type EraseClosedPermissionRequestsResult struct{}

// EraseClosedPermissionRequestsHandler handles EraseClosedPermissionRequests.
type EraseClosedPermissionRequestsHandler struct {
	db           *linq.DB
	clock        clock.Service
	eraseDeleted func(ctx context.Context) error
	// filesHoldDeleted says that rows were deleted and eraseDeleted hasn't worked since.
	filesHoldDeleted atomic.Bool
}

// NewEraseClosedPermissionRequestsHandler returns the handler. eraseDeleted
// removes from the files what the database still keeps of deleted rows.
func NewEraseClosedPermissionRequestsHandler(db *linq.DB, clock clock.Service, eraseDeleted func(ctx context.Context) error) *EraseClosedPermissionRequestsHandler {
	return &EraseClosedPermissionRequestsHandler{db: db, clock: clock, eraseDeleted: eraseDeleted}
}

// Handle deletes them in one statement. A request that gets its verdict or is
// kept open at the same moment is either still open or already gone. The files
// are only touched if there was something, because that can hold up the server.
func (handler *EraseClosedPermissionRequestsHandler) Handle(ctx context.Context, _ EraseClosedPermissionRequests) (EraseClosedPermissionRequestsResult, error) {
	askedAfter, heardAfter := models.PermissionRequestLimits(handler.clock.Now())

	deleted, err := handler.db.Source[models.PermissionRequest]().
		Where(func(request models.PermissionRequest) bool {
			return request.AskedAt <= askedAfter || request.LastHeardAt <= heardAfter ||
				!handler.db.Source[models.Agent]().Any(func(agent models.Agent) bool { return agent.SessionID == request.SessionID })
		}).
		ExecuteDelete(ctx)
	if err != nil {
		return EraseClosedPermissionRequestsResult{}, fmt.Errorf("deleting the closed permission requests: %w", err)
	}

	if deleted > 0 {
		handler.filesHoldDeleted.Store(true)
	}

	if !handler.filesHoldDeleted.Load() {
		return EraseClosedPermissionRequestsResult{}, nil
	}

	if err := handler.eraseDeleted(ctx); err != nil {
		return EraseClosedPermissionRequestsResult{}, fmt.Errorf("erasing the closed permission requests: %w", err)
	}

	handler.filesHoldDeleted.Store(false)

	return EraseClosedPermissionRequestsResult{}, nil
}
