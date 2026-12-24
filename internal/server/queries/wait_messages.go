package queries

import (
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"context"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// WaitMessages asks for what was said in a room after the message After. If
// there is nothing yet, it waits until there is or until the context is done.
type WaitMessages struct {
	RoomID uuid.UUID
	After  uuid.UUID
	// Person is who reads.
	Person string
}

// WaitMessagesResult holds the messages, the oldest first.
type WaitMessagesResult struct {
	Messages []models.Message
	// Answered holds, by ID, what Messages reply to.
	Answered map[uuid.UUID]models.Message
	// Images holds, by the ID of their message, what is known about the images of
	// Messages.
	Images map[uuid.UUID][]models.ImageInfo
}

// WaitMessagesHandler handles WaitMessages.
type WaitMessagesHandler struct {
	db  *linq.DB
	hub *hub.Hub
}

// NewWaitMessagesHandler returns the handler.
func NewWaitMessagesHandler(db *linq.DB, hub *hub.Hub) *WaitMessagesHandler {
	return &WaitMessagesHandler{db: db, hub: hub}
}

// Handle reads the thread, and waits if it has nothing new.
func (handler *WaitMessagesHandler) Handle(ctx context.Context, query WaitMessages) (WaitMessagesResult, error) {
	var position int

	err := readAsMember(ctx, handler.db, query.RoomID, query.Person, func(ctx context.Context, transaction *linq.DB) error {
		var err error

		position, err = positionOf(ctx, transaction, query.RoomID, query.After)

		return err
	})
	if err != nil {
		return WaitMessagesResult{}, err
	}

	return waitUntilFound(ctx, handler.hub, query.RoomID, func() (WaitMessagesResult, bool, error) {
		var result WaitMessagesResult

		// Every round, because the person may leave or be removed while they wait. The
		// event that says so ends the wait.
		err := readAsMember(ctx, handler.db, query.RoomID, query.Person, func(ctx context.Context, transaction *linq.DB) error {
			var err error

			result.Messages, err = messagesAfter(ctx, transaction, query.RoomID, position)
			if err != nil {
				return err
			}

			result.Answered, err = models.AnsweredMessages(ctx, transaction.NewSession(), query.RoomID, result.Messages)
			if err != nil {
				return err
			}

			result.Images, err = models.ImagesOf(ctx, transaction, result.Messages)

			return err
		})
		if err != nil {
			return WaitMessagesResult{}, false, err
		}

		return result, len(result.Messages) > 0, nil
	})
}
