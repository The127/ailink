package commands

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// messagesPerStep is how many messages EraseDeletedRooms deletes in one statement.
const messagesPerStep = 500

// EraseDeletedRooms erases what DeleteRoom left of the rooms: their messages, their
// images and their names. The server sends it after each deletion, when it starts and
// regularly, so that a room is erased also if the server stopped meanwhile.
type EraseDeletedRooms struct{}

// EraseDeletedRoomsResult is empty.
type EraseDeletedRoomsResult struct{}

// EraseDeletedRoomsHandler handles EraseDeletedRooms.
type EraseDeletedRoomsHandler struct {
	db           *linq.DB
	eraseDeleted func(ctx context.Context) error
	// filesHoldDeleted says that there was a deleted room and eraseDeleted hasn't worked since.
	filesHoldDeleted atomic.Bool
}

// NewEraseDeletedRoomsHandler returns the handler. eraseDeleted removes from the
// files what the database still keeps of deleted rows.
func NewEraseDeletedRoomsHandler(db *linq.DB, eraseDeleted func(ctx context.Context) error) *EraseDeletedRoomsHandler {
	return &EraseDeletedRoomsHandler{db: db, eraseDeleted: eraseDeleted}
}

// Handle erases one room after the other. It goes on with the next room if one fails,
// and the next call tries that one again.
func (handler *EraseDeletedRoomsHandler) Handle(ctx context.Context, _ EraseDeletedRooms) (EraseDeletedRoomsResult, error) {
	roomIDs, err := handler.db.Source[models.Room]().
		Where(models.DeletedRoom(handler.db)).
		Select(func(room models.Room) uuid.UUID { return room.ID }).
		ToList(ctx)
	if err != nil {
		return EraseDeletedRoomsResult{}, fmt.Errorf("reading which rooms were deleted: %w", err)
	}

	var errs []error

	for _, roomID := range roomIDs {
		handler.filesHoldDeleted.Store(true)

		errs = append(errs, handler.eraseRoom(ctx, roomID))
	}

	if handler.filesHoldDeleted.Load() {
		errs = append(errs, handler.eraseFromFiles(ctx))
	}

	return EraseDeletedRoomsResult{}, errors.Join(errs...)
}

func (handler *EraseDeletedRoomsHandler) eraseFromFiles(ctx context.Context) error {
	if err := handler.eraseDeleted(ctx); err != nil {
		return fmt.Errorf("erasing the deleted rooms: %w", err)
	}

	handler.filesHoldDeleted.Store(false)

	return nil
}

// eraseRoom deletes the messages in small steps and then the room. Each statement
// commits by itself, so other requests get their turn in between. The database
// refuses to delete the room while anything still belongs to it.
func (handler *EraseDeletedRoomsHandler) eraseRoom(ctx context.Context, roomID uuid.UUID) error {
	for {
		positions, err := handler.db.Source[models.Message]().
			Where(func(message models.Message) bool { return message.RoomID == roomID }).
			OrderBy(func(message models.Message) any { return message.Position }).
			Take(messagesPerStep).
			Select(func(message models.Message) int { return message.Position }).
			ToList(ctx)
		if err != nil {
			return fmt.Errorf("reading what is left of a deleted room: %w", err)
		}

		if len(positions) == 0 {
			break
		}

		if err := handler.deleteMessages(ctx, positions); err != nil {
			return err
		}
	}

	_, err := handler.db.Source[models.Room]().
		Where(func(room models.Room) bool { return room.ID == roomID }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting a room that nobody is in: %w", err)
	}

	return nil
}

func (handler *EraseDeletedRoomsHandler) deleteMessages(ctx context.Context, positions []int) error {
	if err := handler.deleteImages(ctx, positions); err != nil {
		return err
	}

	_, err := handler.db.Source[models.IgnoredQuestion]().
		Where(func(ignored models.IgnoredQuestion) bool { return slices.Contains(positions, ignored.MessagePosition) }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting the ignored questions of a deleted room: %w", err)
	}

	_, err = handler.db.Source[models.Message]().
		Where(func(message models.Message) bool { return slices.Contains(positions, message.Position) }).
		ExecuteDelete(ctx)
	if err != nil {
		return fmt.Errorf("deleting the messages of a deleted room: %w", err)
	}

	return nil
}

// deleteImages deletes one image at a time, because SQLite writes zeros over each one
// and an image can have 5 MB.
func (handler *EraseDeletedRoomsHandler) deleteImages(ctx context.Context, positions []int) error {
	imageIDs, err := handler.db.Source[models.Image]().
		Where(func(image models.Image) bool { return slices.Contains(positions, image.MessagePosition) }).
		Select(func(image models.Image) uuid.UUID { return image.ID }).
		ToList(ctx)
	if err != nil {
		return fmt.Errorf("reading which images a deleted room has: %w", err)
	}

	for _, imageID := range imageIDs {
		_, err := handler.db.Source[models.Image]().
			Where(func(image models.Image) bool { return image.ID == imageID }).
			ExecuteDelete(ctx)
		if err != nil {
			return fmt.Errorf("deleting an image of a deleted room: %w", err)
		}
	}

	return nil
}
