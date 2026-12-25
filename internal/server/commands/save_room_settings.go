package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// SaveRoomSettings stores what a person chose for their AIs in one room.
type SaveRoomSettings struct {
	RoomID          uuid.UUID
	Owner           string
	AnswersEveryone bool
}

// SaveRoomSettingsResult is empty.
type SaveRoomSettingsResult struct{}

// SaveRoomSettingsHandler handles SaveRoomSettings.
type SaveRoomSettingsHandler struct {
	db          *linq.DB
	idGenerator uuid.Generator
}

// NewSaveRoomSettingsHandler returns the handler.
func NewSaveRoomSettingsHandler(db *linq.DB, idGenerator uuid.Generator) *SaveRoomSettingsHandler {
	return &SaveRoomSettingsHandler{db: db, idGenerator: idGenerator}
}

// Handle stores the choice in one statement, so of two at once the later one stays.
func (handler *SaveRoomSettingsHandler) Handle(ctx context.Context, command SaveRoomSettings) (SaveRoomSettingsResult, error) {
	id, err := newID(handler.idGenerator, "the settings for the room")
	if err != nil {
		return SaveRoomSettingsResult{}, err
	}

	settings := &models.OwnerRoomSettings{ID: id, RoomID: command.RoomID, Owner: command.Owner, AnswersEveryone: &command.AnswersEveryone}

	err = inRoomAsMember(ctx, handler.db, command.RoomID, command.Owner, func(ctx context.Context, transaction *linq.DB) error {
		_, err := transaction.Source[models.OwnerRoomSettings]().Upsert(ctx, settings,
			func(stored models.OwnerRoomSettings) any {
				return models.OwnerRoomKey{RoomID: stored.RoomID, Owner: stored.Owner}
			},
			func(_, incoming models.OwnerRoomSettings) models.OwnerRoomSettings {
				return models.OwnerRoomSettings{AnswersEveryone: incoming.AnswersEveryone}
			})
		if err != nil {
			return fmt.Errorf("storing the settings for the room: %w", err)
		}

		return nil
	})
	if err != nil {
		return SaveRoomSettingsResult{}, err
	}

	return SaveRoomSettingsResult{}, nil
}
