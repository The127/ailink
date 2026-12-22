package queries

import (
	"ailink/internal/hub"
	"ailink/internal/models"
	"context"

	"github.com/The127/golinq/linq"
)

// WaitMentions waits until a person mentions the AI in something it has not read.
type WaitMentions struct {
	Agent models.Agent
}

// WaitMentionsResult holds everything unread that the AI may see.
type WaitMentionsResult struct {
	Messages []models.Message
}

// WaitMentionsHandler handles WaitMentions.
type WaitMentionsHandler struct {
	db  *linq.DB
	hub *hub.Hub
}

// NewWaitMentionsHandler returns the handler.
func NewWaitMentionsHandler(db *linq.DB, hub *hub.Hub) *WaitMentionsHandler {
	return &WaitMentionsHandler{db: db, hub: hub}
}

// Handle waits, and counts the AI as connected while it does.
func (h *WaitMentionsHandler) Handle(ctx context.Context, query WaitMentions) (WaitMentionsResult, error) {
	h.hub.Heard(query.Agent.ID)
	defer h.hub.Heard(query.Agent.ID)

	for {
		changed := h.hub.Changed()
		// Read every round, because the AI may be removed or replaced while waiting.
		agent, err := findAgent(ctx, h.db, query.Agent.TokenHash)
		if err != nil {
			return WaitMentionsResult{}, err
		}

		unread, err := h.db.NewSession().Source[models.Message]().AsNoTracking().
			Where(func(m models.Message) bool { return m.RoomID == agent.RoomID && m.ID > agent.LastReadID }).
			OrderBy(func(m models.Message) any { return m.ID }).
			ToList(ctx)
		if err != nil {
			return WaitMentionsResult{}, err
		}

		if unread = models.VisibleTo(agent, unread); models.Wakes(agent, unread) {
			return WaitMentionsResult{Messages: unread}, nil
		}

		select {
		case <-changed:
		case <-ctx.Done():
			return WaitMentionsResult{}, ctx.Err()
		}
	}
}
