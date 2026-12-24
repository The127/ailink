package queries

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// ListPermissionRequests asks for what a person's AIs want to do and wait with,
// in every room.
type ListPermissionRequests struct {
	Owner string
}

// ListPermissionRequestsResult holds the requests, the oldest first.
type ListPermissionRequestsResult struct {
	Requests []models.OwnedPermissionRequest
}

// ListPermissionRequestsHandler handles ListPermissionRequests.
type ListPermissionRequestsHandler struct {
	db    *linq.DB
	clock clock.Service
}

// NewListPermissionRequestsHandler returns the handler.
func NewListPermissionRequestsHandler(db *linq.DB, clock clock.Service) *ListPermissionRequestsHandler {
	return &ListPermissionRequestsHandler{db: db, clock: clock}
}

// Handle reads what the sessions of the person's AIs ask, and then the AIs for
// their names. If a session is replaced in between, its requests are left out.
func (handler *ListPermissionRequestsHandler) Handle(ctx context.Context, query ListPermissionRequests) (ListPermissionRequestsResult, error) {
	requests, err := handler.db.NewSession().Source[models.PermissionRequest]().AsNoTracking().
		Where(models.PermissionRequestOpenAt(handler.clock.Now())).
		Where(func(request models.PermissionRequest) bool {
			return request.Verdict == "" && handler.db.Source[models.Agent]().Any(func(agent models.Agent) bool {
				return agent.SessionID == request.SessionID && agent.Owner == query.Owner
			})
		}).
		OrderBy(func(request models.PermissionRequest) any { return request.ID }).
		ToList(ctx)
	if err != nil {
		return ListPermissionRequestsResult{}, fmt.Errorf("listing the permission requests: %w", err)
	}

	if len(requests) == 0 {
		return ListPermissionRequestsResult{}, nil
	}

	agents, err := handler.db.NewSession().Source[models.Agent]().AsNoTracking().
		Where(func(agent models.Agent) bool { return agent.Owner == query.Owner }).
		ToList(ctx)
	if err != nil {
		return ListPermissionRequestsResult{}, fmt.Errorf("reading the AIs that ask: %w", err)
	}

	return ListPermissionRequestsResult{Requests: withAgents(requests, agents)}, nil
}

// withAgents finds the AI of each request.
func withAgents(requests []models.PermissionRequest, agents []models.Agent) []models.OwnedPermissionRequest {
	var owned []models.OwnedPermissionRequest

	for _, request := range requests {
		for _, agent := range agents {
			if agent.SessionID == request.SessionID {
				owned = append(owned, models.OwnedPermissionRequest{Request: request, RoomID: agent.RoomID, AgentName: agent.Name})
			}
		}
	}

	return owned
}
