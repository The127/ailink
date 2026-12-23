package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"

	"github.com/The127/mediatr"
)

type saveRoomSettingsInput struct {
	OfRoom
	WithBody[wire.SaveSettings]
}

func (apiServer server) getSettings(ctx context.Context, _ *noInput) (wire.Settings, error) {
	username, err := usernameFrom(ctx)
	if err != nil {
		return wire.Settings{}, err
	}

	result, err := mediatr.Send[queries.ReadSettingsResult](ctx, apiServer.config.Mediator, queries.ReadSettings{Owner: username})
	if err != nil {
		return wire.Settings{}, err
	}

	return wire.Settings{OtherPeople: toWireOtherPeople(result.AnswersEveryone)}, nil
}

func (apiServer server) saveSettings(ctx context.Context, input *WithBody[wire.SaveSettings]) (done, error) {
	username, err := usernameFrom(ctx)
	if err != nil {
		return done{}, err
	}

	answersEveryone, err := readAnswersEveryone(input.Body)
	if err != nil {
		return done{}, err
	}

	command := commands.SaveSettings{Owner: username, AnswersEveryone: answersEveryone}
	if _, err := mediatr.Send[commands.SaveSettingsResult](ctx, apiServer.config.Mediator, command); err != nil {
		return done{}, err
	}

	return done{}, nil
}

func (apiServer server) getRoomSettings(ctx context.Context, input *OfRoom) (wire.RoomSettings, error) {
	username, err := usernameFrom(ctx)
	if err != nil {
		return wire.RoomSettings{}, err
	}

	query := queries.ReadRoomSettings{RoomID: input.RoomID, Owner: username}

	result, err := mediatr.Send[queries.ReadRoomSettingsResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return wire.RoomSettings{}, err
	}

	if result.AnswersEveryone == nil {
		return wire.RoomSettings{}, nil
	}

	return wire.RoomSettings{OtherPeople: toWireOtherPeople(*result.AnswersEveryone)}, nil
}

func (apiServer server) saveRoomSettings(ctx context.Context, input *saveRoomSettingsInput) (done, error) {
	username, err := usernameFrom(ctx)
	if err != nil {
		return done{}, err
	}

	answersEveryone, err := readAnswersEveryone(input.Body)
	if err != nil {
		return done{}, err
	}

	command := commands.SaveRoomSettings{RoomID: input.RoomID, Owner: username, AnswersEveryone: answersEveryone}
	if _, err := mediatr.Send[commands.SaveRoomSettingsResult](ctx, apiServer.config.Mediator, command); err != nil {
		return done{}, err
	}

	return done{}, nil
}

func (apiServer server) clearRoomSettings(ctx context.Context, input *OfRoom) (done, error) {
	username, err := usernameFrom(ctx)
	if err != nil {
		return done{}, err
	}

	command := commands.ClearRoomSettings{RoomID: input.RoomID, Owner: username}
	if _, err := mediatr.Send[commands.ClearRoomSettingsResult](ctx, apiServer.config.Mediator, command); err != nil {
		return done{}, err
	}

	return done{}, nil
}

// readAnswersEveryone refuses anything but the two choices, so that a mistake in
// a request opens an AI to nobody.
func readAnswersEveryone(body wire.SaveSettings) (bool, error) {
	switch body.OtherPeople {
	case wire.AskFirst:
		return false, nil
	case wire.AnswerEveryone:
		return true, nil
	default:
		return false, badRequest("set otherPeople to " + wire.AskFirst + " or " + wire.AnswerEveryone)
	}
}
