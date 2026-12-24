package queries

import (
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// WaitPermissionVerdict waits until the owner has answered a request of the
// session.
type WaitPermissionVerdict struct {
	SessionID uuid.UUID
	// RoomID is the room of the AI, which never changes.
	RoomID    uuid.UUID
	RequestID uuid.UUID
}

// WaitPermissionVerdictResult is what the owner answered, models.Allow or models.Deny.
type WaitPermissionVerdictResult struct {
	Verdict string
}

// WaitPermissionVerdictHandler handles WaitPermissionVerdict.
type WaitPermissionVerdictHandler struct {
	db         *linq.DB
	hub        *hub.Hub
	clock      clock.Service
	ownerLimit time.Duration
}

// NewWaitPermissionVerdictHandler returns the handler. ownerLimit is how long an
// owner can stay away before their AIs lose access.
func NewWaitPermissionVerdictHandler(db *linq.DB, hub *hub.Hub, clock clock.Service, ownerLimit time.Duration) *WaitPermissionVerdictHandler {
	return &WaitPermissionVerdictHandler{db: db, hub: hub, clock: clock, ownerLimit: ownerLimit}
}

// Handle finds only a request of that session, and only while the session speaks
// for the AI. It checks both in every round, because they can change while it waits.
func (handler *WaitPermissionVerdictHandler) Handle(ctx context.Context, query WaitPermissionVerdict) (WaitPermissionVerdictResult, error) {
	return waitUntilFound(ctx, handler.hub, query.RoomID, func() (WaitPermissionVerdictResult, bool, error) {
		now := handler.clock.Now()

		if _, err := findAgent(ctx, handler.db, models.OwnerAwaySince(now, handler.ownerLimit), models.AgentWithSession(query.SessionID)); err != nil {
			return WaitPermissionVerdictResult{}, false, err
		}

		request, err := handler.db.NewSession().Source[models.PermissionRequest]().AsNoTracking().
			Where(models.PermissionRequestOpenAt(now)).
			Where(func(storedRequest models.PermissionRequest) bool {
				return storedRequest.ID == query.RequestID && storedRequest.SessionID == query.SessionID
			}).
			First(ctx)
		if errors.Is(err, linq.ErrNotFound) {
			return WaitPermissionVerdictResult{}, false, models.ErrNoPermissionRequest
		}

		if err != nil {
			return WaitPermissionVerdictResult{}, false, fmt.Errorf("reading the permission request: %w", err)
		}

		return WaitPermissionVerdictResult{Verdict: request.Verdict}, request.Verdict != "", nil
	})
}
