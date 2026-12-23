package queries

import (
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// WaitMentions waits until a person mentions the AI in something it has not read.
type WaitMentions struct {
	Agent models.Agent
}

// WaitMentionsResult holds everything unread that the AI may see.
type WaitMentionsResult struct {
	Messages []models.Message
	// Questions holds, by ID, the questions that approvals in Messages let
	// through to this AI.
	Questions map[uuid.UUID]models.Message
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
func (handler *WaitMentionsHandler) Handle(ctx context.Context, query WaitMentions) (WaitMentionsResult, error) {
	handler.hub.Heard(query.Agent.ID)
	defer handler.hub.Heard(query.Agent.ID)

	return waitUntilFound(ctx, handler.hub, func() (WaitMentionsResult, bool, error) {
		// Read every round, because the AI may be removed or replaced while waiting.
		agent, err := findAgent(ctx, handler.db, query.Agent.TokenHash)
		if err != nil {
			return WaitMentionsResult{}, false, err
		}

		unread, err := messagesAfter(ctx, handler.db, agent.RoomID, agent.LastReadPosition)
		if err != nil {
			return WaitMentionsResult{}, false, err
		}

		visible := models.VisibleTo(agent, unread)
		if !models.Wakes(agent, visible) {
			return WaitMentionsResult{}, false, nil
		}

		questions, err := handler.approvedQuestions(ctx, agent, visible)

		return WaitMentionsResult{Messages: visible, Questions: questions}, true, err
	})
}

// approvedQuestions reads the questions themselves, which the AI can't see
// otherwise and may have read past.
func (handler *WaitMentionsHandler) approvedQuestions(ctx context.Context, agent models.Agent, messages []models.Message) (map[uuid.UUID]models.Message, error) {
	questions := map[uuid.UUID]models.Message{}

	for _, message := range messages {
		if message.ApprovesFor == nil || *message.ApprovesFor != agent.FullName() {
			continue
		}

		id := *message.Approves

		question, err := handler.db.NewSession().Source[models.Message]().AsNoTracking().
			Where(func(storedMessage models.Message) bool {
				return storedMessage.ID == id && storedMessage.RoomID == agent.RoomID
			}).
			First(ctx)
		if err != nil {
			return nil, fmt.Errorf("reading the approved question: %w", err)
		}

		questions[id] = question
	}

	return questions, nil
}
