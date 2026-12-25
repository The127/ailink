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

// DeleteOwnImage deletes the message that an image belongs to, with its text and all
// its images. Only who added the image or owns the AI that did can, also after they
// left the room.
type DeleteOwnImage struct {
	ImageID uuid.UUID
	Person  string
}

// DeleteOwnImageResult is empty.
type DeleteOwnImageResult struct{}

// DeleteOwnImageHandler handles DeleteOwnImage.
type DeleteOwnImageHandler struct {
	db       *linq.DB
	deletion messageDeletion
}

// NewDeleteOwnImageHandler returns the handler. eraseDeleted removes from the files
// what the database still keeps of deleted rows.
func NewDeleteOwnImageHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator, eraseDeleted func(ctx context.Context) error) *DeleteOwnImageHandler {
	return &DeleteOwnImageHandler{db: db, deletion: messageDeletion{db: db, clock: clock, idGenerator: idGenerator, eraseDeleted: eraseDeleted}}
}

// Handle deletes the message and tells the room, in one save. Of two callers at the
// same time only one does, and for the other one there is no such image anymore. The
// person may not be in the room, so nothing here says more than that.
//
// Like in DeleteMessage, an answer to a deleted question goes with it. If only that
// fails, the caller can't try again here, because the image is gone, but still can in
// the room.
func (handler *DeleteOwnImageHandler) Handle(ctx context.Context, command DeleteOwnImage) (DeleteOwnImageResult, error) {
	var messageID uuid.UUID

	err := saveWithRetry(ctx, handler.db, "deleting the message of the image", func(session *linq.Session) error {
		message, err := handler.messageWithImage(ctx, session, command)
		if err != nil {
			return err
		}

		messageID = message.ID

		return handler.deletion.deleteMessage(ctx, session, message, command.Person)
	})
	if errors.Is(err, models.ErrDeleted) {
		return DeleteOwnImageResult{}, models.ErrNoImage
	}

	if err != nil {
		return DeleteOwnImageResult{}, err
	}

	// The message is out of the thread now, so a caller who leaves must not stop the rest.
	ctx = context.WithoutCancel(ctx)

	if err := handler.deletion.deleteAnswer(ctx, messageID); err != nil {
		return DeleteOwnImageResult{}, err
	}

	return DeleteOwnImageResult{}, handler.deletion.eraseFromFiles(ctx)
}

// messageWithImage finds the message without reading the content of the image.
func (handler *DeleteOwnImageHandler) messageWithImage(ctx context.Context, session *linq.Session, command DeleteOwnImage) (*models.Message, error) {
	position, err := handler.db.Source[models.Image]().
		Where(models.OwnImage(handler.db, command.Person, command.ImageID)).
		Select(func(storedImage models.Image) int { return storedImage.MessagePosition }).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, models.ErrNoImage
	}

	if err != nil {
		return nil, fmt.Errorf("reading which message the image belongs to: %w", err)
	}

	message, err := session.Source[models.Message]().
		Where(func(storedMessage models.Message) bool { return storedMessage.Position == position }).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, models.ErrNoImage
	}

	if err != nil {
		return nil, fmt.Errorf("reading the message of the image: %w", err)
	}

	if message.AuthorsOwner() != command.Person {
		return nil, models.ErrNoImage
	}

	return message, nil
}
