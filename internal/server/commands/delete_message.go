package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// DeleteMessage takes out what someone or one of their AIs wrote. Only that
// person can.
type DeleteMessage struct {
	RoomID    uuid.UUID
	MessageID uuid.UUID
	DeletedBy string
}

// DeleteMessageResult is empty.
type DeleteMessageResult struct{}

// DeleteMessageHandler handles DeleteMessage.
type DeleteMessageHandler struct {
	db           *linq.DB
	clock        clock.Service
	idGenerator  uuid.Generator
	eraseDeleted func(ctx context.Context) error
}

// NewDeleteMessageHandler returns the handler. eraseDeleted removes from the
// files what the database still keeps of deleted rows.
func NewDeleteMessageHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator, eraseDeleted func(ctx context.Context) error) *DeleteMessageHandler {
	return &DeleteMessageHandler{db: db, clock: clock, idGenerator: idGenerator, eraseDeleted: eraseDeleted}
}

// Handle deletes the text and tells the room, in one save. The database refuses
// a second one for the message, so of two callers only one tells the room, and
// both succeed.
//
// An answer to a deleted question goes with it, because it holds a choice that the
// AI wrote.
//
// It deletes the answer and erases the files after every call, so a caller can try
// again if that failed.
func (handler *DeleteMessageHandler) Handle(ctx context.Context, command DeleteMessage) (DeleteMessageResult, error) {
	err := handler.deleteText(ctx, command)
	if err != nil && !errors.Is(err, models.ErrDeleted) {
		return DeleteMessageResult{}, err
	}

	// The text is out of the thread now, so a caller who leaves must not stop the rest.
	ctx = context.WithoutCancel(ctx)

	// The question has no choices anymore, so no answer can come after this. One that
	// came during the save above is found too.
	if err := handler.deleteAnswer(ctx, command.MessageID); err != nil {
		return DeleteMessageResult{}, err
	}

	if err := handler.eraseDeleted(ctx); err != nil {
		return DeleteMessageResult{}, fmt.Errorf("%w: %w", models.ErrNotErased, err)
	}

	return DeleteMessageResult{}, nil
}

func (handler *DeleteMessageHandler) deleteText(ctx context.Context, command DeleteMessage) error {
	return saveWithRetry(ctx, handler.db, "deleting the message", func(session *linq.Session) error {
		return handler.deleteTextIn(ctx, session, command)
	})
}

func (handler *DeleteMessageHandler) deleteTextIn(ctx context.Context, session *linq.Session, command DeleteMessage) error {
	if err := actAsMember(ctx, session, command.RoomID, command.DeletedBy); err != nil {
		return err
	}

	message, err := session.Source[models.Message]().
		Where(models.MessageInRoom(command.RoomID, command.MessageID)).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return models.ErrNoMessage
	}

	if err != nil {
		return fmt.Errorf("reading the message: %w", err)
	}

	if err := message.DeletableBy(command.DeletedBy); err != nil {
		return err
	}

	id, err := newID(handler.idGenerator, "the deletion")
	if err != nil {
		return err
	}

	message.Delete()

	deletion := &models.Message{ID: id, RoomID: message.RoomID, Author: command.DeletedBy, SentAt: handler.clock.Now().UTC(), Deletes: &message.ID}
	if err := session.Add(deletion); err != nil {
		return fmt.Errorf("storing the deletion: %w", err)
	}

	return nil
}

func (handler *DeleteMessageHandler) deleteAnswer(ctx context.Context, questionID uuid.UUID) error {
	return saveWithRetry(ctx, handler.db, "deleting the answer", func(session *linq.Session) error {
		answer, err := session.Source[models.Message]().Where(models.AnswerTo(questionID)).First(ctx)
		if errors.Is(err, linq.ErrNotFound) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("reading the answer: %w", err)
		}

		answer.Delete()

		return nil
	})
}
