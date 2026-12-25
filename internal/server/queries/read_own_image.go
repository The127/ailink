package queries

import (
	"ailink/internal/server/models"
	"context"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// ReadOwnImage asks for an image that the person or one of their AIs added to a
// message, in any room, also in one that the person left.
type ReadOwnImage struct {
	ImageID uuid.UUID
	Person  string
}

// ReadOwnImageResult is the image with its content.
type ReadOwnImageResult struct {
	Image models.Image
}

// ReadOwnImageHandler handles ReadOwnImage.
type ReadOwnImageHandler struct {
	db *linq.DB
}

// NewReadOwnImageHandler returns the handler.
func NewReadOwnImageHandler(db *linq.DB) *ReadOwnImageHandler { return &ReadOwnImageHandler{db: db} }

// Handle reads the image. An image of someone else is the same as none.
func (handler *ReadOwnImageHandler) Handle(ctx context.Context, query ReadOwnImage) (ReadOwnImageResult, error) {
	image, err := readImage(ctx, handler.db, models.OwnImage(handler.db, query.Person, query.ImageID))
	if err != nil {
		return ReadOwnImageResult{}, err
	}

	return ReadOwnImageResult{Image: image}, nil
}
