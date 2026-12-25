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

// ReadRoomSettingsResult holds the choices.
type ReadRoomSettingsResult struct {
	// AnswersEveryone is nil if the person's general choice counts in the room.
	AnswersEveryone *bool
	// OwnAgentsTalk is nil in the same way.
	OwnAgentsTalk *bool
}

// ReadRoomSettingsHandler handles ReadRoomSettings.
type ReadRoomSettingsHandler struct {
	db *linq.DB
}

// NewReadRoomSettingsHandler returns the handler.
func NewReadRoomSettingsHandler(db *linq.DB) *ReadRoomSettingsHandler {
	return &ReadRoomSettingsHandler{db: db}
}

// Handle reads the choices.
func (handler *ReadRoomSettingsHandler) Handle(ctx context.Context, query ReadRoomSettings) (ReadRoomSettingsResult, error) {
	var result ReadRoomSettingsResult

	err := readAsMember(ctx, handler.db, query.RoomID, query.Owner, func(ctx context.Context, transaction *linq.DB) error {
		var err error

		result, err = readRoomSettings(ctx, transaction, query)

		return err
	})

	return result, err
}

func readRoomSettings(ctx context.Context, db *linq.DB, query ReadRoomSettings) (ReadRoomSettingsResult, error) {
	settings, err := db.NewSession().Source[models.OwnerRoomSettings]().AsNoTracking().
		Where(func(stored models.OwnerRoomSettings) bool {
			return stored.RoomID == query.RoomID && stored.Owner == query.Owner
		}).
		First(ctx)
	if err != nil && !errors.Is(err, linq.ErrNotFound) {
		return ReadRoomSettingsResult{}, fmt.Errorf("reading the settings for the room: %w", err)
	}

	// Without a row, both are nil too.
	return ReadRoomSettingsResult{AnswersEveryone: settings.AnswersEveryone, OwnAgentsTalk: settings.OwnAgentsTalk}, nil
}
