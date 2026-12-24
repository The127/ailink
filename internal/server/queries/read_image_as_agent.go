package queries

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// ReadImageAsAgent asks for an image of a message in the AI's room.
type ReadImageAsAgent struct {
	SessionID uuid.UUID
	ImageID   uuid.UUID
}

// ReadImageAsAgentResult is the image with its content.
type ReadImageAsAgentResult struct {
	Image models.Image
}

// ReadImageAsAgentHandler handles ReadImageAsAgent.
type ReadImageAsAgentHandler struct {
	db         *linq.DB
	clock      clock.Service
	ownerLimit time.Duration
}

// NewReadImageAsAgentHandler returns the handler. ownerLimit is how long an owner
// can stay away before their AIs lose access.
func NewReadImageAsAgentHandler(db *linq.DB, clock clock.Service, ownerLimit time.Duration) *ReadImageAsAgentHandler {
	return &ReadImageAsAgentHandler{db: db, clock: clock, ownerLimit: ownerLimit}
}

// Handle reads the image only if the AI may see its message. The refusal is the
// same for an image that isn't there, so it doesn't tell the AI about a question
// that waits for its owner.
func (handler *ReadImageAsAgentHandler) Handle(ctx context.Context, query ReadImageAsAgent) (ReadImageAsAgentResult, error) {
	var result ReadImageAsAgentResult

	// It is one transaction, so an AI whose owner is removed from the room gets
	// nothing afterwards.
	err := handler.db.Transaction(ctx, func(ctx context.Context, transaction *linq.DB) error {
		agent, err := findAgent(ctx, transaction, models.OwnerAwaySince(handler.clock.Now(), handler.ownerLimit), models.AgentWithSession(query.SessionID))
		if err != nil {
			return err
		}

		result.Image, err = readImageKnownTo(ctx, transaction, agent, query.ImageID)

		return err
	})
	if err != nil {
		return ReadImageAsAgentResult{}, err
	}

	return result, nil
}

func readImageKnownTo(ctx context.Context, db *linq.DB, agent models.Agent, imageID uuid.UUID) (models.Image, error) {
	message, err := db.NewSession().Source[models.Message]().AsNoTracking().
		Where(func(message models.Message) bool {
			return message.RoomID == agent.RoomID && db.Source[models.Image]().Any(func(image models.Image) bool {
				return image.ID == imageID && image.MessagePosition == message.Position
			})
		}).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return models.Image{}, models.ErrNoImage
	}

	if err != nil {
		return models.Image{}, fmt.Errorf("reading the message of the image: %w", err)
	}

	known, err := models.KnownTo(ctx, db.NewSession(), agent, message)
	if err != nil {
		return models.Image{}, err
	}

	if !known {
		return models.Image{}, models.ErrNoImage
	}

	return readImage(ctx, db, linq.NewPredicate(func(storedImage models.Image) bool { return storedImage.ID == imageID }))
}
