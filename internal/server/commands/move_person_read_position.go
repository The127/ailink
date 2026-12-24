package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// MovePersonReadPosition notes that a person has read a room up to a message.
// MarkRead does it for the session of an AI.
type MovePersonReadPosition struct {
	RoomID    uuid.UUID
	MessageID uuid.UUID
	Person    string
}

// MovePersonReadPositionResult is empty.
type MovePersonReadPositionResult struct{}

// MovePersonReadPositionHandler handles MovePersonReadPosition.
type MovePersonReadPositionHandler struct {
	db          *linq.DB
	idGenerator uuid.Generator
}

// NewMovePersonReadPositionHandler returns the handler.
func NewMovePersonReadPositionHandler(db *linq.DB, idGenerator uuid.Generator) *MovePersonReadPositionHandler {
	return &MovePersonReadPositionHandler{db: db, idGenerator: idGenerator}
}

// Handle moves the position forward, never back.
func (handler *MovePersonReadPositionHandler) Handle(ctx context.Context, command MovePersonReadPosition) (MovePersonReadPositionResult, error) {
	err := inRoomAsMember(ctx, handler.db, command.RoomID, command.Person, func(ctx context.Context, transaction *linq.DB) error {
		return handler.move(ctx, transaction, command)
	})
	if err != nil {
		return MovePersonReadPositionResult{}, err
	}

	return MovePersonReadPositionResult{}, nil
}

// move lets the database compare the two positions in the statement that stores
// the new one, so of two tabs at once the one that has read further wins.
func (handler *MovePersonReadPositionHandler) move(ctx context.Context, transaction *linq.DB, command MovePersonReadPosition) error {
	message, err := transaction.NewSession().Source[models.Message]().AsNoTracking().
		Where(models.MessageInRoom(command.RoomID, command.MessageID)).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return models.ErrNoMessage
	}

	if err != nil {
		return fmt.Errorf("reading the message: %w", err)
	}

	id, err := newID(handler.idGenerator, "the read position")
	if err != nil {
		return err
	}

	first := &models.PersonReadPosition{ID: id, RoomID: command.RoomID, Person: command.Person, LastReadPosition: message.Position}

	inserted, err := transaction.Source[models.PersonReadPosition]().InsertIgnore(ctx, first,
		func(stored models.PersonReadPosition) any {
			return models.PersonInRoom{RoomID: stored.RoomID, Person: stored.Person}
		})
	if err != nil {
		return fmt.Errorf("storing the first read position: %w", err)
	}

	if inserted > 0 {
		return nil
	}

	// An Upsert can't do it, because golinq can't choose the larger of two values in one.
	_, err = transaction.Source[models.PersonReadPosition]().
		Where(func(stored models.PersonReadPosition) bool {
			return stored.RoomID == command.RoomID && stored.Person == command.Person && stored.LastReadPosition < message.Position
		}).
		ExecuteUpdate(ctx, func(models.PersonReadPosition) models.PersonReadPosition {
			return models.PersonReadPosition{LastReadPosition: message.Position}
		})
	if err != nil {
		return fmt.Errorf("moving the read position: %w", err)
	}

	return nil
}
