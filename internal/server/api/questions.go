package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"

	"github.com/The127/mediatr"
)

type approveQuestionInput struct {
	OfMessage
	WithBody[wire.ApproveQuestion]
}

type ignoreQuestionInput struct {
	OfMessage
	WithBody[wire.IgnoreQuestion]
}

func (apiServer server) listOpenQuestions(ctx context.Context, _ *noInput) ([]wire.OpenQuestion, error) {
	username, err := usernameFrom(ctx)
	if err != nil {
		return nil, err
	}

	query := queries.ListOpenQuestions{Owner: username}

	result, err := mediatr.Send[queries.ListOpenQuestionsResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.Questions, toWireOpenQuestion), nil
}

func (apiServer server) approveQuestion(ctx context.Context, input *approveQuestionInput) (wire.Message, error) {
	username, err := usernameFrom(ctx)
	if err != nil {
		return wire.Message{}, err
	}

	command := commands.ApproveQuestion{RoomID: input.RoomID, MessageID: input.MessageID, Owner: username, AgentName: input.Body.Agent}

	result, err := mediatr.Send[commands.ApproveQuestionResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Message{}, err
	}

	return toWireMessage(result.Message), nil
}

func (apiServer server) ignoreQuestion(ctx context.Context, input *ignoreQuestionInput) (done, error) {
	username, err := usernameFrom(ctx)
	if err != nil {
		return done{}, err
	}

	command := commands.IgnoreQuestion{RoomID: input.RoomID, MessageID: input.MessageID, Owner: username, AgentName: input.Body.Agent}

	if _, err := mediatr.Send[commands.IgnoreQuestionResult](ctx, apiServer.config.Mediator, command); err != nil {
		return done{}, err
	}

	return done{}, nil
}
