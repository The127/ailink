package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
)

func (apiServer server) joinRoom(ctx context.Context, input *WithBody[wire.JoinRoom]) (wire.Joined, error) {
	command := commands.JoinRoom{Code: input.Body.Code}

	result, err := mediatr.Send[commands.JoinRoomResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Joined{}, err
	}

	return wire.Joined{
		Token:  result.Token,
		Name:   result.Agent.FullName(),
		Owner:  result.Agent.Owner,
		Room:   toWireRoom(result.Room),
		Recent: toWireList(result.Recent, toWireMessage),
	}, nil
}

func (apiServer server) readMentions(ctx context.Context, input *AfterMessage) ([]wire.Message, error) {
	agent, err := agentFrom(ctx)
	if err != nil {
		return nil, err
	}

	// Asking for what comes after a message says that it was read.
	command := commands.MarkRead{SessionID: agent.SessionID, MessageID: input.After}
	if _, err := mediatr.Send[commands.MarkReadResult](ctx, apiServer.config.Mediator, command); err != nil {
		return nil, err
	}

	query := queries.WaitMentions{SessionID: agent.SessionID, RoomID: agent.RoomID}

	result, err := longPoll[queries.WaitMentionsResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return withQuestions(toWireList(result.Messages, toWireMessage), result.Questions), nil
}

func (apiServer server) postAsAgent(ctx context.Context, input *WithBody[wire.PostMessage]) (wire.Message, error) {
	agent, err := agentFrom(ctx)
	if err != nil {
		return wire.Message{}, err
	}

	text, err := readText(input.Body)
	if err != nil {
		return wire.Message{}, err
	}

	command := commands.PostAsAgent{SessionID: agent.SessionID, Text: text}

	result, err := mediatr.Send[commands.PostAsAgentResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Message{}, err
	}

	return toWireMessage(result.Message), nil
}

// withQuestions puts each approved question next to its approval, for the AI
// that may now answer it.
func withQuestions(messages []wire.Message, questions map[uuid.UUID]models.Message) []wire.Message {
	for index, message := range messages {
		if message.Approval == nil {
			continue
		}

		if question, found := questions[message.Approval.MessageID]; found {
			messages[index].Approval.Question = &wire.Question{From: question.Author, Text: question.Text}
		}
	}

	return messages
}
