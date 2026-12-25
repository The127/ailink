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
	db       *linq.DB
	deletion messageDeletion
}

// NewDeleteMessageHandler returns the handler. eraseDeleted removes from the
// files what the database still keeps of deleted rows.
func NewDeleteMessageHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator, eraseDeleted func(ctx context.Context) error) *DeleteMessageHandler {
	return &DeleteMessageHandler{db: db, deletion: messageDeletion{db: db, clock: clock, idGenerator: idGenerator, eraseDeleted: eraseDeleted}}
}

// Handle deletes the text and the images and tells the room, in one save. The
// database refuses a second one for the message, so of two callers only one tells the room, and
// both succeed.
//
// An answer to a deleted question goes with it, because it holds a choice that the
// AI wrote.
//
// It deletes the answer and erases the files after every call, so a caller can try
// again if that failed.
func (handler *DeleteMessageHandler) Handle(ctx context.Context, command DeleteMessage) (DeleteMessageResult, error) {
	err := handler.deleteWritten(ctx, command)
	if err != nil && !errors.Is(err, models.ErrDeleted) {
		return DeleteMessageResult{}, err
	}

	// The message is out of the thread now, so a caller who leaves must not stop the rest.
	ctx = context.WithoutCancel(ctx)

	// The question has no choices anymore, so no answer can come after this. One that
	// came during the save above is found too.
	if err := handler.deleteAnswer(ctx, command.MessageID); err != nil {
		return DeleteMessageResult{}, err
	}

	return DeleteMessageResult{}, handler.deletion.eraseFromFiles(ctx)
}

// deleteWritten starts over if someone else deletes the message in between, because
// an image that is gone can't be deleted again. Then it finds the message deleted.
func (handler *DeleteMessageHandler) deleteWritten(ctx context.Context, command DeleteMessage) error {
	return saveWithRetry(ctx, handler.db, "deleting the message", func(session *linq.Session) error {
		return handler.deleteWrittenIn(ctx, session, command)
	})
}

func (handler *DeleteMessageHandler) deleteWrittenIn(ctx context.Context, session *linq.Session, command DeleteMessage) error {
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

	return handler.deletion.deleteMessage(ctx, session, message, command.DeletedBy)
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
