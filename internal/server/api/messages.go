package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"

	"github.com/The127/mediatr"
)

func (apiServer server) readMessages(request requestWith[noBody]) ([]wire.Message, error) {
	roomID, err := request.pathID("room")
	if err != nil {
		return nil, err
	}

	afterID, err := request.afterID()
	if err != nil {
		return nil, err
	}

	query := queries.WaitMessages{RoomID: roomID, After: afterID}

	result, err := longPoll[queries.WaitMessagesResult](request.Context(), apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.Messages, toWireMessage), nil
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

	return toWireMessage(result.Message), nil
}

func (apiServer server) approveQuestion(request requestWith[wire.ApproveQuestion]) (wire.Message, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return wire.Message{}, err
	}

	roomID, err := request.pathID("room")
	if err != nil {
		return wire.Message{}, err
	}

	messageID, err := request.pathID("message")
	if err != nil {
		return wire.Message{}, err
	}

	input, err := request.readBody()
	if err != nil {
		return wire.Message{}, err
	}

	command := commands.ApproveQuestion{RoomID: roomID, MessageID: messageID, Owner: username, AgentName: input.Agent}

	result, err := mediatr.Send[commands.ApproveQuestionResult](request.Context(), apiServer.config.Mediator, command)
	if err != nil {
		return wire.Message{}, err
	}

	return toWireMessage(result.Message), nil
}
