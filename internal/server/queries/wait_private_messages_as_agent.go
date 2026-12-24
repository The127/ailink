package queries

import (
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"context"
	"fmt"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// WaitPrivateMessagesAsAgent waits until the owner of an AI has written something
// in private that none of the AI's sessions has read.
type WaitPrivateMessagesAsAgent struct {
	SessionID uuid.UUID
	// AgentID is the AI of the session, which never changes.
	AgentID uuid.UUID
}

// WaitPrivateMessagesAsAgentResult holds all of it, the oldest first.
type WaitPrivateMessagesAsAgentResult struct {
	Agent    models.Agent
	Messages []models.PrivateMessage
}

// WaitPrivateMessagesAsAgentHandler handles WaitPrivateMessagesAsAgent.
type WaitPrivateMessagesAsAgentHandler struct {
	db         *linq.DB
	hub        *hub.Hub
	clock      clock.Service
	ownerLimit time.Duration
}

// NewWaitPrivateMessagesAsAgentHandler returns the handler. ownerLimit is how long
// an owner can stay away before their AIs lose access.
func NewWaitPrivateMessagesAsAgentHandler(db *linq.DB, hub *hub.Hub, clock clock.Service, ownerLimit time.Duration) *WaitPrivateMessagesAsAgentHandler {
	return &WaitPrivateMessagesAsAgentHandler{db: db, hub: hub, clock: clock, ownerLimit: ownerLimit}
}

// Handle waits. It doesn't count the session as connected, because the whole room
// sees that. WaitMentions does it.
func (handler *WaitPrivateMessagesAsAgentHandler) Handle(ctx context.Context, query WaitPrivateMessagesAsAgent) (WaitPrivateMessagesAsAgentResult, error) {
	return waitUntilFound(ctx, handler.hub, query.AgentID, func() (WaitPrivateMessagesAsAgentResult, bool, error) {
		// Read every round, because the session may be removed, replaced or lose its access while waiting.
		agent, err := findAgent(ctx, handler.db, models.OwnerAwaySince(handler.clock.Now(), handler.ownerLimit), models.AgentWithSession(query.SessionID))
		if err != nil {
			return WaitPrivateMessagesAsAgentResult{}, false, err
		}

		messages, err := handler.db.NewSession().Source[models.PrivateMessage]().AsNoTracking().
			Where(func(message models.PrivateMessage) bool {
				return message.AgentID == agent.ID && !message.FromAgent && !message.Received
			}).
			OrderBy(func(message models.PrivateMessage) any { return message.Position }).
			ToList(ctx)
		if err != nil {
			return WaitPrivateMessagesAsAgentResult{}, false, fmt.Errorf("reading the private chat: %w", err)
		}

		return WaitPrivateMessagesAsAgentResult{Agent: agent, Messages: messages}, len(messages) > 0, nil
	})
}
