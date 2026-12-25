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

// messageDeletion is what every way to delete a message has in common. Whoever uses
// it checks first who may delete the message.
type messageDeletion struct {
	db           *linq.DB
	clock        clock.Service
	idGenerator  uuid.Generator
	eraseDeleted func(ctx context.Context) error
}

// deleteMessage makes it part of the session's save that the text and the images go
// away and that the room is told. The database refuses a second deletion of the
// message with ErrDeleted. The save has a conflict if an image is gone by then.
func (deletion messageDeletion) deleteMessage(ctx context.Context, session *linq.Session, message *models.Message, deletedBy string) error {
	if err := deletion.removeImages(ctx, session, *message); err != nil {
		return err
	}

	id, err := newID(deletion.idGenerator, "the deletion")
	if err != nil {
		return err
	}

	message.Delete()

	entry := &models.Message{ID: id, Kind: models.DeletionEntry, RoomID: message.RoomID, Author: deletedBy, SentAt: deletion.clock.Now().UTC(), Deletes: &message.ID}
	if err := session.Add(entry); err != nil {
		return fmt.Errorf("storing the deletion: %w", err)
	}

	return nil
}

// removeImages makes the images' deletion part of the session's save, without
// reading their content. Images are only stored together with their message, so
// none can come later.
func (deletion messageDeletion) removeImages(ctx context.Context, session *linq.Session, message models.Message) error {
	images, err := models.ImagesOf(ctx, deletion.db, []models.Message{message})
	if err != nil {
		return err
	}

	for _, info := range images[message.ID] {
		image := &models.Image{ID: info.ID, MessagePosition: info.MessagePosition}
		if err := session.Attach(image); err != nil {
			return fmt.Errorf("deleting an image: %w", err)
		}

		if err := session.Remove(image); err != nil {
			return fmt.Errorf("deleting an image: %w", err)
		}
	}

	return nil
}

// deleteAnswer empties the answer to a deleted question, if there is one. The question
// has no choices anymore, so no answer can come after this. One that came while the
// question was deleted is found too.
func (deletion messageDeletion) deleteAnswer(ctx context.Context, questionID uuid.UUID) error {
	return saveWithRetry(ctx, deletion.db, "deleting the answer", func(session *linq.Session) error {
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

// eraseFromFiles removes what the database's files still hold of deleted messages.
func (deletion messageDeletion) eraseFromFiles(ctx context.Context) error {
	if err := deletion.eraseDeleted(ctx); err != nil {
		return fmt.Errorf("%w: %w", models.ErrNotErased, err)
	}

	return nil
}
