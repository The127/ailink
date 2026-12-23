package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"

	"github.com/The127/mediatr"
)

func (apiServer server) listOpenQuestions(request requestWith[noBody]) ([]wire.OpenQuestion, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return nil, err
	}

	query := queries.ListOpenQuestions{Owner: username}

	result, err := mediatr.Send[queries.ListOpenQuestionsResult](request.Context(), apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.Questions, toWireOpenQuestion), nil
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

func (apiServer server) ignoreQuestion(request requestWith[wire.IgnoreQuestion]) (struct{}, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return struct{}{}, err
	}

	roomID, err := request.pathID("room")
	if err != nil {
		return struct{}{}, err
	}

	messageID, err := request.pathID("message")
	if err != nil {
		return struct{}{}, err
	}

	input, err := request.readBody()
	if err != nil {
		return struct{}{}, err
	}

	command := commands.IgnoreQuestion{RoomID: roomID, MessageID: messageID, Owner: username, AgentName: input.Agent}

	if _, err := mediatr.Send[commands.IgnoreQuestionResult](request.Context(), apiServer.config.Mediator, command); err != nil {
		return struct{}{}, err
	}

	return struct{}{}, nil
}
