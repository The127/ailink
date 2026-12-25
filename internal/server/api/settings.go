package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"

	"github.com/The127/mediatr"
)

type saveSettingsInput struct {
	AsUser
	WithBody[wire.SaveSettings]
}

type saveAutoModeWarningInput struct {
	AsUser
	WithBody[wire.SaveAutoModeWarning]
}

type saveOwnAgentsTalkInput struct {
	AsUser
	WithBody[wire.SaveOwnAgentsTalk]
}

type saveOwnAgentsTalkLimitInput struct {
	AsUser
	WithBody[wire.SaveOwnAgentsTalkLimit]
}

type saveRoomOwnAgentsTalkInput struct {
	AsUser
	OfRoom
	WithBody[wire.SaveOwnAgentsTalk]
}

type saveRoomSettingsInput struct {
	AsUser
	OfRoom
	WithBody[wire.SaveSettings]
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
	command := commands.SaveSettings{Owner: input.Username, AnswersEveryone: input.Body.OtherPeople == wire.AnswerEveryone}
	if _, err := mediatr.Send[commands.SaveSettingsResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}

func (apiServer server) saveAutoModeWarning(ctx context.Context, input *saveAutoModeWarningInput) error {
	command := commands.SaveAutoModeWarning{Owner: input.Username, Hidden: input.Body.Hidden}
	if _, err := mediatr.Send[commands.SaveAutoModeWarningResult](ctx, apiServer.config.Mediator, command); err != nil {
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
	command := commands.SaveRoomSettings{RoomID: input.RoomID, Owner: input.Username, AnswersEveryone: input.Body.OtherPeople == wire.AnswerEveryone}
	if _, err := mediatr.Send[commands.SaveRoomSettingsResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}

func (apiServer server) clearRoomSettings(ctx context.Context, input *inRoomInput) error {
	command := commands.ClearRoomSettings{RoomID: input.RoomID, Owner: input.Username}
	if _, err := mediatr.Send[commands.ClearRoomSettingsResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}

func (apiServer server) saveOwnAgentsTalk(ctx context.Context, input *saveOwnAgentsTalkInput) error {
	command := commands.SaveOwnAgentsTalk{Owner: input.Username, Allowed: input.Body.Allowed}
	if _, err := mediatr.Send[commands.SaveOwnAgentsTalkResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}

func (apiServer server) saveOwnAgentsTalkLimit(ctx context.Context, input *saveOwnAgentsTalkLimitInput) error {
	command := commands.SaveOwnAgentsTalkLimit{Owner: input.Username, Limit: input.Body.Limit}
	if _, err := mediatr.Send[commands.SaveOwnAgentsTalkLimitResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}

func (apiServer server) saveRoomOwnAgentsTalk(ctx context.Context, input *saveRoomOwnAgentsTalkInput) error {
	command := commands.SaveRoomOwnAgentsTalk{RoomID: input.RoomID, Owner: input.Username, Allowed: input.Body.Allowed}
	if _, err := mediatr.Send[commands.SaveRoomOwnAgentsTalkResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}

func (apiServer server) clearRoomOwnAgentsTalk(ctx context.Context, input *inRoomInput) error {
	command := commands.ClearRoomOwnAgentsTalk{RoomID: input.RoomID, Owner: input.Username}
	if _, err := mediatr.Send[commands.ClearRoomOwnAgentsTalkResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}
