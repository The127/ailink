package queries

import (
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// WaitMentions waits until a person mentions the AI in something that its
// session has not read and that doesn't wait for the owner's approval.
type WaitMentions struct {
	SessionID uuid.UUID
	// RoomID is the room of the AI, which never changes.
	RoomID uuid.UUID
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
	db         *linq.DB
	hub        *hub.Hub
	clock      clock.Service
	ownerLimit time.Duration
}

// NewWaitMentionsHandler returns the handler. ownerLimit is how long an owner
// can stay away before their AIs lose access.
func NewWaitMentionsHandler(db *linq.DB, hub *hub.Hub, clock clock.Service, ownerLimit time.Duration) *WaitMentionsHandler {
	return &WaitMentionsHandler{db: db, hub: hub, clock: clock, ownerLimit: ownerLimit}
}

// Handle waits, and counts the session as connected while it does.
func (handler *WaitMentionsHandler) Handle(ctx context.Context, query WaitMentions) (WaitMentionsResult, error) {
	handler.hub.Heard(query.SessionID)
	defer handler.hub.Heard(query.SessionID)

	return waitUntilFound(ctx, handler.hub, query.RoomID, func() (WaitMentionsResult, bool, error) {
		// Read every round, because the session may be removed, replaced or lose its access while waiting.
		agent, err := findAgent(ctx, handler.db, models.OwnerAwaySince(handler.clock.Now(), handler.ownerLimit), models.AgentWithSession(query.SessionID))
		if err != nil {
			return WaitMentionsResult{}, false, err
		}

		unread, err := messagesAfter(ctx, handler.db, agent.RoomID, agent.Session.Row.LastReadPosition)
		if err != nil {
			return WaitMentionsResult{}, false, err
		}

		visible := models.VisibleTo(agent, unread)
		if !models.Wakes(agent, visible) {
			return WaitMentionsResult{}, false, nil
		}

		questions, err := handler.approvedQuestions(ctx, agent, visible)
		if err != nil {
			return WaitMentionsResult{}, false, err
		}

		visible = withoutApprovalsOfDeleted(visible, questions)

		return WaitMentionsResult{Messages: visible, Questions: questions}, models.Wakes(agent, visible), nil
	})
}

// withoutApprovalsOfDeleted drops the approvals whose question was deleted, and
// the question itself, so that the AI isn't woken for something it can't answer.
func withoutApprovalsOfDeleted(messages []models.Message, questions map[uuid.UUID]models.Message) []models.Message {
	maps.DeleteFunc(questions, func(_ uuid.UUID, question models.Message) bool { return question.Deleted })

	return slices.DeleteFunc(messages, func(message models.Message) bool {
		if message.Approves == nil {
			return false
		}

		_, found := questions[*message.Approves]

		return !found
	})
}

// approvedQuestions reads the questions themselves, which the AI can't see
// otherwise and may have read past.
func (handler *WaitMentionsHandler) approvedQuestions(ctx context.Context, agent models.Agent, messages []models.Message) (map[uuid.UUID]models.Message, error) {
	var questionIDs []uuid.UUID

	for _, message := range messages {
		if message.ApprovesFor != nil && *message.ApprovesFor == agent.FullName() {
			questionIDs = append(questionIDs, *message.Approves)
		}
	}

	stored, err := handler.db.NewSession().Source[models.Message]().AsNoTracking().
		Where(func(storedMessage models.Message) bool {
			return storedMessage.RoomID == agent.RoomID && slices.Contains(questionIDs, storedMessage.ID)
		}).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the approved questions: %w", err)
	}

	questions := make(map[uuid.UUID]models.Message, len(stored))
	for _, question := range stored {
		questions[question.ID] = question
	}

	for _, questionID := range questionIDs {
		if _, found := questions[questionID]; !found {
			return nil, fmt.Errorf("reading the approved question %s: %w", questionID, linq.ErrNotFound)
		}
	}

	return questions, nil
}
