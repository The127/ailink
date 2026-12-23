package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"

	"github.com/The127/mediatr"
)

func (apiServer server) readMessages(request requestWith[noBody]) ([]wire.Message, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return nil, err
	}

	roomID, err := request.pathID("room")
	if err != nil {
		return nil, err
	}

	afterID, err := request.queryID(afterParameter)
	if err != nil {
		return nil, err
	}

	query := queries.WaitMessages{RoomID: roomID, After: afterID}

	result, err := longPoll[queries.WaitMessagesResult](request.Context(), apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.Messages, toWireMessageFor(username)), nil
}

func (apiServer server) readHistory(request requestWith[noBody]) (wire.History, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return wire.History{}, err
	}

	roomID, err := request.pathID("room")
	if err != nil {
		return wire.History{}, err
	}

	beforeID, err := request.queryID(beforeParameter)
	if err != nil {
		return wire.History{}, err
	}

	query := queries.ReadHistory{RoomID: roomID, Before: beforeID}

	result, err := mediatr.Send[queries.ReadHistoryResult](request.Context(), apiServer.config.Mediator, query)
	if err != nil {
		return wire.History{}, err
	}

	return wire.History{Messages: toWireList(result.Messages, toWireMessageFor(username)), HasOlder: result.HasOlder}, nil
}

func (apiServer server) postMessage(request requestWith[wire.PostMessage]) (wire.Message, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return wire.Message{}, err
	}

	roomID, err := request.pathID("room")
	if err != nil {
		return wire.Message{}, err
	}

	text, err := readText(request)
	if err != nil {
		return wire.Message{}, err
	}

	command := commands.PostMessage{RoomID: roomID, Author: username, Text: text}

	result, err := mediatr.Send[commands.PostMessageResult](request.Context(), apiServer.config.Mediator, command)
	if err != nil {
		return wire.Message{}, err
	}

	return toWireMessageFor(username)(result.Message), nil
}
