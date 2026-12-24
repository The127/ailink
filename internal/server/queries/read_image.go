package queries

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// ReadImage asks for an image of a message, for someone who is in the room.
type ReadImage struct {
	RoomID    uuid.UUID
	MessageID uuid.UUID
	ImageID   uuid.UUID
	// Person is who reads.
	Person string
}

// ReadImageResult is the image with its content.
type ReadImageResult struct {
	Image models.Image
}

// ReadImageHandler handles ReadImage.
type ReadImageHandler struct {
	db *linq.DB
}

// NewReadImageHandler returns the handler.
func NewReadImageHandler(db *linq.DB) *ReadImageHandler { return &ReadImageHandler{db: db} }

// Handle reads the image through its message, so that whoever may not read the
// one doesn't get the other. If someone deletes the message in between, there is
// no image anymore.
func (handler *ReadImageHandler) Handle(ctx context.Context, query ReadImage) (ReadImageResult, error) {
	var result ReadImageResult

	err := readAsMember(ctx, handler.db, query.RoomID, query.Person, func(ctx context.Context, transaction *linq.DB) error {
		position, err := positionOf(ctx, transaction, query.RoomID, query.MessageID)
		if err != nil {
			return err
		}

		result.Image, err = readImage(ctx, transaction, linq.NewPredicate(func(storedImage models.Image) bool {
			return storedImage.ID == query.ImageID && storedImage.MessagePosition == position
		}))

		return err
	})
	if err != nil {
		return ReadImageResult{}, err
	}

	return result, nil
}

func readImage(ctx context.Context, db *linq.DB, wanted linq.Predicate[models.Image]) (models.Image, error) {
	image, err := db.NewSession().Source[models.Image]().AsNoTracking().Where(wanted).First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return models.Image{}, models.ErrNoImage
	}

	if err != nil {
		return models.Image{}, fmt.Errorf("reading the image: %w", err)
	}

	return image, nil
}
