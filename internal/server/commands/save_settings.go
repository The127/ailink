package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// SaveSettings changes what a person chose for their AIs in every room. A choice
// that is nil stays as it is.
type SaveSettings struct {
	Owner                 string
	AnswersEveryone       *bool
	AutoModeWarningHidden *bool
	OwnAgentsTalk         *bool
	OwnAgentsTalkLimit    *int
}

// SaveSettingsResult is empty.
type SaveSettingsResult struct{}

// SaveSettingsHandler handles SaveSettings.
type SaveSettingsHandler struct {
	db          *linq.DB
	idGenerator uuid.Generator
}

// NewSaveSettingsHandler returns the handler.
func NewSaveSettingsHandler(db *linq.DB, idGenerator uuid.Generator) *SaveSettingsHandler {
	return &SaveSettingsHandler{db: db, idGenerator: idGenerator}
}

// Handle writes only the choices that differ from the stored ones, so of two saves
// at once neither undoes what the other changed. The database refuses a limit that
// is too small or too large, and then nothing is stored.
func (handler *SaveSettingsHandler) Handle(ctx context.Context, command SaveSettings) (SaveSettingsResult, error) {
	if command == (SaveSettings{Owner: command.Owner}) {
		return SaveSettingsResult{}, models.ErrNoSettingToChange
	}

	id, err := newID(handler.idGenerator, "the settings")
	if err != nil {
		return SaveSettingsResult{}, err
	}

	err = handler.db.Transaction(ctx, func(ctx context.Context, transaction *linq.DB) error {
		session := transaction.NewSession()

		settings, err := storedOwnerSettings(ctx, transaction, session, models.NewOwnerSettings(id, command.Owner))
		if err != nil {
			return err
		}

		settings.AnswersEveryone = models.ChosenOr(command.AnswersEveryone, settings.AnswersEveryone)
		settings.AutoModeWarningHidden = models.ChosenOr(command.AutoModeWarningHidden, settings.AutoModeWarningHidden)
		settings.OwnAgentsTalk = models.ChosenOr(command.OwnAgentsTalk, settings.OwnAgentsTalk)
		settings.OwnAgentsTalkLimit = models.ChosenOr(command.OwnAgentsTalkLimit, settings.OwnAgentsTalkLimit)

		if err := session.SaveChanges(ctx); err != nil {
			return fmt.Errorf("storing the settings: %w", err)
		}

		return nil
	})
	if err != nil {
		return SaveSettingsResult{}, err
	}

	return SaveSettingsResult{}, nil
}

// storedOwnerSettings stores the initial settings for someone who never chose, and
// loads the row that is there then.
func storedOwnerSettings(ctx context.Context, transaction *linq.DB, session *linq.Session, initial *models.OwnerSettings) (*models.OwnerSettings, error) {
	_, err := transaction.Source[models.OwnerSettings]().InsertIgnore(ctx, initial,
		func(stored models.OwnerSettings) any { return stored.Owner })
	if err != nil {
		return nil, fmt.Errorf("adding the settings: %w", err)
	}

	settings, err := session.Source[models.OwnerSettings]().Find(ctx, initial.ID)
	if err != nil {
		return nil, fmt.Errorf("reading the settings: %w", err)
	}

	return settings, nil
}
