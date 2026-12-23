package queries

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// historyPage is how many messages one ReadHistory returns at most.
const historyPage = 100

// ReadHistory asks for the last messages before the message Before, or for the
// newest ones if that is uuid.Nil. It doesn't wait.
type ReadHistory struct {
	RoomID uuid.UUID
	Before uuid.UUID
	// Person is who reads.
	Person string
}

// ReadHistoryResult holds the messages, the oldest first.
type ReadHistoryResult struct {
	Messages []models.Message
	// HasOlder says whether the room has messages before these.
	HasOlder bool
	// FirstUnreadID is the oldest message that counts as unread for the person, or
	// nil if they have read everything. It can be older than Messages. Only the
	// newest part has it.
	FirstUnreadID *uuid.UUID
	// Answered holds, by ID, what Messages reply to.
	Answered map[uuid.UUID]models.Message
}

// ReadHistoryHandler handles ReadHistory.
type ReadHistoryHandler struct {
	db *linq.DB
}

// NewReadHistoryHandler returns the handler.
func NewReadHistoryHandler(db *linq.DB) *ReadHistoryHandler {
	return &ReadHistoryHandler{db: db}
}

// Handle reads one part of the thread.
func (handler *ReadHistoryHandler) Handle(ctx context.Context, query ReadHistory) (ReadHistoryResult, error) {
	if err := requireRoom(ctx, handler.db, query.RoomID); err != nil {
		return ReadHistoryResult{}, err
	}

	position := afterTheNewest

	if !query.Before.IsNil() {
		var err error

		position, err = positionOf(ctx, handler.db, query.RoomID, query.Before)
		if err != nil {
			return ReadHistoryResult{}, err
		}
	}

	// The one more only tells whether there is anything older.
	messages, err := messagesBefore(ctx, handler.db, query.RoomID, position, historyPage+1)
	if err != nil {
		return ReadHistoryResult{}, err
	}

	result := ReadHistoryResult{Messages: messages}
	if len(messages) > historyPage {
		result = ReadHistoryResult{Messages: messages[1:], HasOlder: true}
	}

	result.Answered, err = models.AnsweredMessages(ctx, handler.db.NewSession(), query.RoomID, result.Messages)
	if err != nil {
		return ReadHistoryResult{}, err
	}

	if query.Before.IsNil() {
		// It comes after the messages. The other way round, a message that is saved in
		// between would be one of them and not be known as unread.
		result.FirstUnreadID, err = firstUnread(ctx, handler.db, query.RoomID, query.Person)
	}

	return result, err
}

func firstUnread(ctx context.Context, db *linq.DB, roomID uuid.UUID, person string) (*uuid.UUID, error) {
	lastReadPosition, err := lastReadPositionOf(ctx, db, roomID, person)
	if err != nil {
		return nil, err
	}

	message, err := unreadAfter(db, roomID, person, lastReadPosition).First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		// The person has read everything.
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("reading the first unread message: %w", err)
	}

	return &message.ID, nil
}

// unreadAfter is what counts as unread after a position, the oldest first.
func unreadAfter(db *linq.DB, roomID uuid.UUID, person string, position int) linq.Query[models.Message] {
	return db.Source[models.Message]().
		Where(func(message models.Message) bool { return message.RoomID == roomID && message.Position > position }).
		Where(models.CountsAsUnread(person)).
		OrderBy(func(message models.Message) any { return message.Position })
}

// lastReadPositionOf is 0 for someone who has read nothing in the room.
func lastReadPositionOf(ctx context.Context, db *linq.DB, roomID uuid.UUID, person string) (int, error) {
	readPosition, err := db.NewSession().Source[models.PersonReadPosition]().AsNoTracking().
		Where(func(stored models.PersonReadPosition) bool { return stored.RoomID == roomID && stored.Person == person }).
		First(ctx)
	if err != nil && !errors.Is(err, linq.ErrNotFound) {
		return 0, fmt.Errorf("reading the read position: %w", err)
	}

	return readPosition.LastReadPosition, nil
}
