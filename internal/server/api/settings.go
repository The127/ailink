package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"

	"github.com/The127/mediatr"
)

func (apiServer server) getSettings(request requestWith[noBody]) (wire.Settings, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return wire.Settings{}, err
	}

	result, err := mediatr.Send[queries.ReadSettingsResult](request.Context(), apiServer.config.Mediator, queries.ReadSettings{Owner: username})
	if err != nil {
		return wire.Settings{}, err
	}

	return wire.Settings{OtherPeople: toWireOtherPeople(result.AnswersEveryone)}, nil
}

func (apiServer server) saveSettings(request requestWith[wire.SaveSettings]) (struct{}, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return struct{}{}, err
	}

	answersEveryone, err := readAnswersEveryone(request)
	if err != nil {
		return struct{}{}, err
	}

	command := commands.SaveSettings{Owner: username, AnswersEveryone: answersEveryone}
	if _, err := mediatr.Send[commands.SaveSettingsResult](request.Context(), apiServer.config.Mediator, command); err != nil {
		return struct{}{}, err
	}

	return struct{}{}, nil
}

func (apiServer server) getRoomSettings(request requestWith[noBody]) (wire.RoomSettings, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return wire.RoomSettings{}, err
	}

	roomID, err := request.pathID("room")
	if err != nil {
		return wire.RoomSettings{}, err
	}

	query := queries.ReadRoomSettings{RoomID: roomID, Owner: username}

	result, err := mediatr.Send[queries.ReadRoomSettingsResult](request.Context(), apiServer.config.Mediator, query)
	if err != nil {
		return wire.RoomSettings{}, err
	}

	if result.AnswersEveryone == nil {
		return wire.RoomSettings{}, nil
	}

	return wire.RoomSettings{OtherPeople: toWireOtherPeople(*result.AnswersEveryone)}, nil
}

func (apiServer server) saveRoomSettings(request requestWith[wire.SaveSettings]) (struct{}, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return struct{}{}, err
	}

	roomID, err := request.pathID("room")
	if err != nil {
		return struct{}{}, err
	}

	answersEveryone, err := readAnswersEveryone(request)
	if err != nil {
		return struct{}{}, err
	}

	command := commands.SaveRoomSettings{RoomID: roomID, Owner: username, AnswersEveryone: answersEveryone}
	if _, err := mediatr.Send[commands.SaveRoomSettingsResult](request.Context(), apiServer.config.Mediator, command); err != nil {
		return struct{}{}, err
	}

	return struct{}{}, nil
}

func (apiServer server) clearRoomSettings(request requestWith[noBody]) (struct{}, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return struct{}{}, err
	}

	roomID, err := request.pathID("room")
	if err != nil {
		return struct{}{}, err
	}

	command := commands.ClearRoomSettings{RoomID: roomID, Owner: username}
	if _, err := mediatr.Send[commands.ClearRoomSettingsResult](request.Context(), apiServer.config.Mediator, command); err != nil {
		return struct{}{}, err
	}

	return struct{}{}, nil
}

// readAnswersEveryone refuses anything but the two choices, so that a mistake in
// a request opens an AI to nobody.
func readAnswersEveryone(request requestWith[wire.SaveSettings]) (bool, error) {
	input, err := request.readBody()
	if err != nil {
		return false, err
	}

	switch input.OtherPeople {
	case wire.AskFirst:
		return false, nil
	case wire.AnswerEveryone:
		return true, nil
	default:
		return false, badRequest("set otherPeople to " + wire.AskFirst + " or " + wire.AnswerEveryone)
	}
}
