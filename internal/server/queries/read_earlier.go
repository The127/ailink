package queries

import (
	"ailink/internal/server/models"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// earlierPage is how much of the thread one ReadEarlier looks at. What the AI
// may not see counts too.
const earlierPage = 50

// ReadEarlier asks for what an AI may see of the last messages before the message
// Before, with what it said itself. If that is uuid.Nil, there are none. It doesn't wait, and it doesn't
// change what counts as read.
type ReadEarlier struct {
	SessionID uuid.UUID
	Before    uuid.UUID
}

// ReadEarlierResult holds the messages, the oldest first.
type ReadEarlierResult struct {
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
	// HasOlder says whether something was said before this part.
	HasOlder bool
	// FirstMessageID is where this part starts, also if the AI may not see that
	// message. It is uuid.Nil when the part is empty.
	FirstMessageID uuid.UUID
}

// ReadEarlierHandler handles ReadEarlier.
type ReadEarlierHandler struct {
	db         *linq.DB
	clock      clock.Service
	ownerLimit time.Duration
}

// NewReadEarlierHandler returns the handler. ownerLimit is how long an owner can
// stay away before their AIs lose access.
func NewReadEarlierHandler(db *linq.DB, clock clock.Service, ownerLimit time.Duration) *ReadEarlierHandler {
	return &ReadEarlierHandler{db: db, clock: clock, ownerLimit: ownerLimit}
}

// Handle reads one part of the thread of the AI's own room.
func (handler *ReadEarlierHandler) Handle(ctx context.Context, query ReadEarlier) (ReadEarlierResult, error) {
	agent, err := findAgent(ctx, handler.db, models.OwnerAwaySince(handler.clock.Now(), handler.ownerLimit), models.AgentWithSession(query.SessionID))
	if err != nil {
		return ReadEarlierResult{}, err
	}

	position, err := positionOf(ctx, handler.db, agent.RoomID, query.Before)
	if err != nil {
		return ReadEarlierResult{}, err
	}

	// The one more only tells whether there is anything older.
	said, err := saidBefore(ctx, handler.db, agent.RoomID, position, earlierPage+1)
	if err != nil {
		return ReadEarlierResult{}, err
	}

	if len(said) == 0 {
		return ReadEarlierResult{}, nil
	}

	hasOlder := len(said) > earlierPage
	if hasOlder {
		said = said[1:]
	}

	// Unlike for what is new, the AI's own messages are part of it. A new session
	// doesn't know what the one before it said.
	conversation := models.ConversationOf(agent, said)

	questions, err := models.ApprovedQuestions(ctx, handler.db.NewSession(), agent, conversation)
	if err != nil {
		return ReadEarlierResult{}, err
	}

	conversation = models.WithoutApprovalsOfDeleted(agent, conversation, questions)

	visible := models.WithQuestions(conversation, questions)

	answered, err := models.AnsweredVisibleTo(ctx, handler.db.NewSession(), agent, visible)
	if err != nil {
		return ReadEarlierResult{}, err
	}

	images, err := models.ImagesOf(ctx, handler.db, visible)
	if err != nil {
		return ReadEarlierResult{}, err
	}

	return ReadEarlierResult{
		Messages: conversation, Questions: questions, Answered: answered, Images: images,
		HasOlder: hasOlder, FirstMessageID: said[0].ID,
	}, nil
}

// saidBefore is like messagesBefore, but events, deletions and what was deleted
// don't count. Otherwise a room that starts with them would seem to have older
// messages.
func saidBefore(ctx context.Context, db *linq.DB, roomID uuid.UUID, position, count int) ([]models.Message, error) {
	messages, err := db.NewSession().Source[models.Message]().AsNoTracking().
		Where(func(storedMessage models.Message) bool {
			return storedMessage.RoomID == roomID && storedMessage.Position < position &&
				storedMessage.Event == nil && !storedMessage.Deleted && storedMessage.Deletes == nil
		}).
		OrderByDescending(func(storedMessage models.Message) any { return storedMessage.Position }).
		Take(count).
		ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the thread: %w", err)
	}

	slices.Reverse(messages)

	return messages, nil
}
