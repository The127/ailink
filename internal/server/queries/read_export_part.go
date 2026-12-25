package queries

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// exportPart is how many messages one ReadExportPart returns at most. A long room
// would otherwise have to fit into memory at once.
const exportPart = 100

// ReadExportPart asks for the next messages for a file with the whole room, after
// the message After, or from the start if that is uuid.Nil.
type ReadExportPart struct {
	RoomID uuid.UUID
	After  uuid.UUID
	// Person is who reads.
	Person string
}

// ReadExportPartResult holds the messages, the oldest first. Events, approvals and
// deleted messages aren't among them.
type ReadExportPartResult struct {
	RoomName string
	Messages []models.Message
	// HasMore says whether there are messages after these.
	HasMore bool
	// Answered holds, by ID, what Messages reply to.
	Answered map[uuid.UUID]models.Message
	// Images holds, by the ID of their message, what is known about the images of
	// Messages.
	Images map[uuid.UUID][]models.ImageInfo
}

// ReadExportPartHandler handles ReadExportPart.
type ReadExportPartHandler struct {
	db *linq.DB
}

// NewReadExportPartHandler returns the handler.
func NewReadExportPartHandler(db *linq.DB) *ReadExportPartHandler {
	return &ReadExportPartHandler{db: db}
}

// Handle reads one part. Every part checks again that the person is in the room, so
// someone who is removed in between doesn't get the next one.
func (handler *ReadExportPartHandler) Handle(ctx context.Context, query ReadExportPart) (ReadExportPartResult, error) {
	var result ReadExportPartResult

	err := readAsMember(ctx, handler.db, query.RoomID, query.Person, func(ctx context.Context, transaction *linq.DB) error {
		var err error

		result, err = readExportPart(ctx, transaction, query)

		return err
	})
	if err != nil {
		return ReadExportPartResult{}, err
	}

	return result, nil
}

func readExportPart(ctx context.Context, db *linq.DB, query ReadExportPart) (ReadExportPartResult, error) {
	room, err := db.NewSession().Source[models.Room]().AsNoTracking().
		Where(func(storedRoom models.Room) bool { return storedRoom.ID == query.RoomID }).
		First(ctx)
	if err != nil {
		return ReadExportPartResult{}, fmt.Errorf("reading the room: %w", err)
	}

	position, err := positionOf(ctx, db, query.RoomID, query.After)
	if err != nil {
		return ReadExportPartResult{}, err
	}

	// The one more only tells whether there is anything after them.
	messages, err := writtenAfter(ctx, db, query.RoomID, position, exportPart+1)
	if err != nil {
		return ReadExportPartResult{}, err
	}

	result := ReadExportPartResult{RoomName: room.Name, Messages: messages}
	if len(messages) > exportPart {
		result.Messages, result.HasMore = messages[:exportPart], true
	}

	result.Answered, err = models.AnsweredMessages(ctx, db.NewSession(), query.RoomID, result.Messages)
	if err != nil {
		return ReadExportPartResult{}, err
	}

	result.Images, err = models.ImagesOf(ctx, db, result.Messages)

	return result, err
}
