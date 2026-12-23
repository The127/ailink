package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"net/http"

	"github.com/The127/mediatr"
)

func (apiServer server) readMessages(request *http.Request) (any, error) {
	roomID, err := pathID(request, "room")
	if err != nil {
		return nil, err
	}

	afterID, err := afterParameter(request)
	if err != nil {
		return nil, err
	}

	query := queries.WaitMessages{RoomID: roomID, After: afterID}

	result, err := longPoll[queries.WaitMessagesResult](request, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.Messages, toWireMessage), nil
}

func (apiServer server) postMessage(request *http.Request) (any, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return nil, err
	}

	roomID, err := pathID(request, "room")
	if err != nil {
		return nil, err
	}

	text, err := readText(request)
	if err != nil {
		return nil, err
	}

	command := commands.PostMessage{RoomID: roomID, Author: username, Text: text}

	result, err := mediatr.Send[commands.PostMessageResult](request.Context(), apiServer.config.Mediator, command)
	if err != nil {
		return nil, err
	}

	return toWireMessage(result.Message), nil
}

func (apiServer server) approveQuestion(request *http.Request) (any, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return nil, err
	}

	roomID, err := pathID(request, "room")
	if err != nil {
		return nil, err
	}

	messageID, err := pathID(request, "message")
	if err != nil {
		return nil, err
	}

	input, err := readJSON[wire.ApproveQuestion](request)
	if err != nil {
		return nil, err
	}

	command := commands.ApproveQuestion{RoomID: roomID, MessageID: messageID, Owner: username, AgentName: input.Agent}

	result, err := mediatr.Send[commands.ApproveQuestionResult](request.Context(), apiServer.config.Mediator, command)
	if err != nil {
		return nil, err
	}

	return toWireMessage(result.Message), nil
}
