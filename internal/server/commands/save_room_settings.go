package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// SaveRoomSettings changes what a person chose for their AIs in one room.
type SaveRoomSettings struct {
	RoomID          uuid.UUID
	Owner           string
	AnswersEveryone models.RoomChoiceChange[bool]
	OwnAgentsTalk   models.RoomChoiceChange[bool]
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

// Handle writes only the choices that differ from the stored ones, so of two saves
// at once neither undoes what the other changed. It leaves alone how many messages
// the person's AIs sent each other, so nothing here gets them past the limit.
func (handler *SaveRoomSettingsHandler) Handle(ctx context.Context, command SaveRoomSettings) (SaveRoomSettingsResult, error) {
	if command == (SaveRoomSettings{RoomID: command.RoomID, Owner: command.Owner}) {
		return SaveRoomSettingsResult{}, models.ErrNoSettingToChange
	}

	id, err := newID(handler.idGenerator, "the settings for the room")
	if err != nil {
		return SaveRoomSettingsResult{}, err
	}

	err = inRoomAsMember(ctx, handler.db, command.RoomID, command.Owner, func(ctx context.Context, transaction *linq.DB) error {
		session := transaction.NewSession()

		settings, err := storedOwnerRoomSettings(ctx, transaction, session, &models.OwnerRoomSettings{ID: id, RoomID: command.RoomID, Owner: command.Owner})
		if err != nil {
			return err
		}

		settings.AnswersEveryone = command.AnswersEveryone.Over(settings.AnswersEveryone)
		settings.OwnAgentsTalk = command.OwnAgentsTalk.Over(settings.OwnAgentsTalk)

		if err := session.SaveChanges(ctx); err != nil {
			return fmt.Errorf("storing the settings for the room: %w", err)
		}

		return nil
	})
	if err != nil {
		return SaveRoomSettingsResult{}, err
	}

	return SaveRoomSettingsResult{}, nil
}

// storedOwnerRoomSettings stores the initial settings for someone who never chose
// anything for the room, and loads the row that is there then.
func storedOwnerRoomSettings(ctx context.Context, transaction *linq.DB, session *linq.Session, initial *models.OwnerRoomSettings) (*models.OwnerRoomSettings, error) {
	_, err := transaction.Source[models.OwnerRoomSettings]().InsertIgnore(ctx, initial,
		func(stored models.OwnerRoomSettings) any {
			return models.OwnerRoomKey{RoomID: stored.RoomID, Owner: stored.Owner}
		})
	if err != nil {
		return nil, fmt.Errorf("adding the settings for the room: %w", err)
	}

	settings, err := session.Source[models.OwnerRoomSettings]().Find(ctx, initial.ID)
	if err != nil {
		return nil, fmt.Errorf("reading the settings for the room: %w", err)
	}

	return settings, nil
}
