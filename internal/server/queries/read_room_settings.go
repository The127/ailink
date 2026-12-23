package queries

import (
	"ailink/internal/server/models"
	"context"
	"errors"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// ReadRoomSettings asks for what a person chose for their AIs in one room.
type ReadRoomSettings struct {
	RoomID uuid.UUID
	Owner  string
}

// ReadRoomSettingsResult holds the choice.
type ReadRoomSettingsResult struct {
	// AnswersEveryone is nil if the person's general choice counts in the room.
	AnswersEveryone *bool
}

// ReadRoomSettingsHandler handles ReadRoomSettings.
type ReadRoomSettingsHandler struct {
	db *linq.DB
}

// NewReadRoomSettingsHandler returns the handler.
func NewReadRoomSettingsHandler(db *linq.DB) *ReadRoomSettingsHandler {
	return &ReadRoomSettingsHandler{db: db}
}

// Handle reads the choice.
func (handler *ReadRoomSettingsHandler) Handle(ctx context.Context, query ReadRoomSettings) (ReadRoomSettingsResult, error) {
	if err := requireRoom(ctx, handler.db, query.RoomID); err != nil {
		return ReadRoomSettingsResult{}, err
	}

	settings, err := handler.db.NewSession().Source[models.OwnerRoomSettings]().AsNoTracking().
		Where(func(stored models.OwnerRoomSettings) bool {
			return stored.RoomID == query.RoomID && stored.Owner == query.Owner
		}).
		First(ctx)
	if errors.Is(err, linq.ErrNotFound) {
		return ReadRoomSettingsResult{}, nil
	}

	if err != nil {
		return ReadRoomSettingsResult{}, fmt.Errorf("reading the settings for the room: %w", err)
	}

	return ReadRoomSettingsResult{AnswersEveryone: &settings.AnswersEveryone}, nil
}
