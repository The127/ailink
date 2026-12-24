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

// DeletePrivateMessage takes out what an AI or its owner wrote in their private
// chat. Only the owner can.
type DeletePrivateMessage struct {
	RoomID    uuid.UUID
	AgentID   uuid.UUID
	Owner     string
	MessageID uuid.UUID
}

// DeletePrivateMessageResult is empty.
type DeletePrivateMessageResult struct{}

// DeletePrivateMessageHandler handles DeletePrivateMessage.
type DeletePrivateMessageHandler struct {
	db           *linq.DB
	clock        clock.Service
	idGenerator  uuid.Generator
	eraseDeleted func(ctx context.Context) error
}

// NewDeletePrivateMessageHandler returns the handler. eraseDeleted removes from the
// files what the database still keeps of deleted rows.
func NewDeletePrivateMessageHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator, eraseDeleted func(ctx context.Context) error) *DeletePrivateMessageHandler {
	return &DeletePrivateMessageHandler{db: db, clock: clock, idGenerator: idGenerator, eraseDeleted: eraseDeleted}
}

// Handle deletes the text and tells the owner's open pages, in one save. The database
// refuses a second deletion of the message, so of two callers only one adds an entry,
// and both succeed.
//
// It erases the files after every call, so a caller can try again if that failed.
func (handler *DeletePrivateMessageHandler) Handle(ctx context.Context, command DeletePrivateMessage) (DeletePrivateMessageResult, error) {
	err := handler.deleteWritten(ctx, command)
	// The AI was removed after it was read here, so this ends when it isn't found.
	for errors.Is(err, linq.ErrForeignKeyViolation) && ctx.Err() == nil {
		err = handler.deleteWritten(ctx, command)
	}

	if err != nil && !errors.Is(err, models.ErrDeleted) {
		return DeletePrivateMessageResult{}, err
	}

	// The message is out of the chat now, so a caller who leaves must not stop the rest.
	if err := handler.eraseDeleted(context.WithoutCancel(ctx)); err != nil {
		return DeletePrivateMessageResult{}, fmt.Errorf("%w: %w", models.ErrPrivateNotErased, err)
	}

	return DeletePrivateMessageResult{}, nil
}

// deleteWritten raises the version of the AI's session. If the AI is removed, marks
// messages as read or gets a new session at that moment, one of the two saves starts
// over. A new session is given the end of the chat, and so never gets the text after
// the deletion.
func (handler *DeletePrivateMessageHandler) deleteWritten(ctx context.Context, command DeletePrivateMessage) error {
	return saveWithRetry(ctx, handler.db, "deleting the private message", func(session *linq.Session) error {
		if _, err := models.ReadMember(ctx, session, command.RoomID, command.Owner); err != nil {
			return err
		}

		agent, err := readAgentWithSession(ctx, session, models.AgentOfOwner(command.RoomID, command.AgentID, command.Owner))
		if err != nil {
			return err
		}

		message, err := readWrittenPrivately(ctx, session, agent.ID, command.MessageID)
		if err != nil {
			return err
		}

		id, err := newID(handler.idGenerator, "the deletion")
		if err != nil {
			return err
		}

		message.Delete()

		if err := session.Add(models.PrivateDeletion(id, *message, handler.clock.Now().UTC())); err != nil {
			return fmt.Errorf("storing the deletion: %w", err)
		}

		if err := session.RaiseVersion(agent.Session.Row); err != nil {
			return fmt.Errorf("raising the version of the session: %w", err)
		}

		return nil
	})
}

// readWrittenPrivately reads what the AI or its owner wrote, and refuses the entry of
// a deletion.
func readWrittenPrivately(ctx context.Context, session *linq.Session, agentID, messageID uuid.UUID) (*models.PrivateMessage, error) {
	message, err := session.Source[models.PrivateMessage]().
		Where(models.PrivateMessageInChat(agentID, messageID)).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return nil, models.ErrNoMessage
	}

	if err != nil {
		return nil, fmt.Errorf("reading the private message: %w", err)
	}

	if message.Deletes != nil {
		return nil, models.ErrNothingWritten
	}

	return message, nil
}
