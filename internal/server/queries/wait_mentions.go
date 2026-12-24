package queries

import (
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"context"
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
	// through to this AI, and those of the AI that Messages answer.
	Questions map[uuid.UUID]models.Message
	// Answered holds, by ID, what Messages and Questions reply to, as far as the
	// AI may see it.
	Answered map[uuid.UUID]models.Message
	// Images holds, by the ID of their message, what is known about the images of
	// Messages and Questions.
	Images map[uuid.UUID][]models.ImageInfo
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

		questions, err := models.ApprovedQuestions(ctx, handler.db.NewSession(), agent, visible)
		if err != nil {
			return WaitMentionsResult{}, false, err
		}

		visible = models.WithoutApprovalsOfDeleted(agent, visible, questions)

		if !models.Wakes(agent, visible) {
			return WaitMentionsResult{}, false, nil
		}

		said := models.WithQuestions(visible, questions)

		answered, err := models.AnsweredVisibleTo(ctx, handler.db.NewSession(), agent, said)
		if err != nil {
			return WaitMentionsResult{}, false, err
		}

		images, err := models.ImagesOf(ctx, handler.db, said)
		if err != nil {
			return WaitMentionsResult{}, false, err
		}

		return WaitMentionsResult{Messages: visible, Questions: questions, Answered: answered, Images: images}, true, nil
	})
}
