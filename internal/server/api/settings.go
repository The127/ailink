package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"

	"github.com/The127/mediatr"
)

type saveSettingsInput struct {
	AsUser
	WithBody[wire.SaveSettings]
}

type saveRoomSettingsInput struct {
	AsUser
	OfRoom
	WithBody[wire.SaveRoomSettings]
}

func (apiServer server) getSettings(ctx context.Context, input *AsUser) (wire.Settings, error) {
	result, err := mediatr.Send[queries.ReadSettingsResult](ctx, apiServer.config.Mediator, queries.ReadSettings{Owner: input.Username})
	if err != nil {
		return wire.Settings{}, err
	}

	return wire.Settings{
		OtherPeople: toWireOtherPeople(result.AnswersEveryone), AutoModeWarningHidden: result.AutoModeWarningHidden,
		OwnAgentsTalk: result.OwnAgentsTalk, OwnAgentsTalkLimit: result.OwnAgentsTalkLimit,
	}, nil
}

func (apiServer server) saveSettings(ctx context.Context, input *saveSettingsInput) error {
	command := commands.SaveSettings{
		Owner: input.Username, AnswersEveryone: toAnswersEveryone(input.Body.OtherPeople), AutoModeWarningHidden: input.Body.AutoModeWarningHidden,
		OwnAgentsTalk: input.Body.OwnAgentsTalk, OwnAgentsTalkLimit: input.Body.OwnAgentsTalkLimit,
	}
	if _, err := mediatr.Send[commands.SaveSettingsResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}

// getOwnerSettings tells an AI only the settings that its program needs.
func (apiServer server) getOwnerSettings(ctx context.Context, input *AsAgent) (wire.OwnerSettings, error) {
	result, err := mediatr.Send[queries.ReadSettingsResult](ctx, apiServer.config.Mediator, queries.ReadSettings{Owner: input.Agent.Owner})
	if err != nil {
		return wire.OwnerSettings{}, err
	}

	return wire.OwnerSettings{AutoModeWarningHidden: result.AutoModeWarningHidden}, nil
}

func (apiServer server) getRoomSettings(ctx context.Context, input *inRoomInput) (wire.RoomSettings, error) {
	query := queries.ReadRoomSettings{RoomID: input.RoomID, Owner: input.Username}

	result, err := mediatr.Send[queries.ReadRoomSettingsResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return wire.RoomSettings{}, err
	}

	settings := wire.RoomSettings{OwnAgentsTalk: result.OwnAgentsTalk}
	if result.AnswersEveryone != nil {
		settings.OtherPeople = toWireOtherPeople(*result.AnswersEveryone)
	}

	return settings, nil
}

func (apiServer server) saveRoomSettings(ctx context.Context, input *saveRoomSettingsInput) error {
	otherPeople, ownAgentsTalk := input.Body.OtherPeople, input.Body.OwnAgentsTalk

	command := commands.SaveRoomSettings{
		RoomID: input.RoomID, Owner: input.Username,
		AnswersEveryone: models.RoomChoiceChange[bool]{Changes: otherPeople.Sent, To: toAnswersEveryone(otherPeople.Value)},
		OwnAgentsTalk:   models.RoomChoiceChange[bool]{Changes: ownAgentsTalk.Sent, To: ownAgentsTalk.Value},
	}

	if _, err := mediatr.Send[commands.SaveRoomSettingsResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}

// toAnswersEveryone returns nil if there is no choice.
func toAnswersEveryone(otherPeople *string) *bool {
	if otherPeople == nil {
		return nil
	}

	return new(*otherPeople == wire.AnswerEveryone)
}
