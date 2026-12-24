package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"

	"github.com/The127/mediatr"
)

type approveQuestionInput struct {
	AsUser
	OfMessage
	WithBody[wire.ApproveQuestion]
}

type answerQuestionInput struct {
	AsUser
	OfMessage
	WithBody[wire.AnswerQuestion]
}

type ignoreQuestionInput struct {
	AsUser
	OfMessage
	WithBody[wire.IgnoreQuestion]
}

func (apiServer server) listOpenQuestions(ctx context.Context, input *AsUser) ([]wire.OpenQuestion, error) {
	query := queries.ListOpenQuestions{Owner: input.Username}

	result, err := mediatr.Send[queries.ListOpenQuestionsResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.Questions, func(question models.OpenQuestion) wire.OpenQuestion {
		wireQuestion := toWireOpenQuestion(question)
		wireQuestion.Images = toWireImages(result.Images[question.MessageID])

		return wireQuestion
	}), nil
}

func (apiServer server) approveQuestion(ctx context.Context, input *approveQuestionInput) (wire.Message, error) {
	command := commands.ApproveQuestion{RoomID: input.RoomID, MessageID: input.MessageID, Owner: input.Username, AgentName: input.Body.Agent}

	result, err := mediatr.Send[commands.ApproveQuestionResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Message{}, err
	}

	return toWireMessage(result.Message), nil
}

func (apiServer server) answerQuestion(ctx context.Context, input *answerQuestionInput) (wire.Message, error) {
	command := commands.AnswerQuestion{RoomID: input.RoomID, MessageID: input.MessageID, Owner: input.Username, Choice: input.Body.Choice}

	result, err := mediatr.Send[commands.AnswerQuestionResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Message{}, err
	}

	return toWireMessage(result.Message), nil
}

func (apiServer server) ignoreQuestion(ctx context.Context, input *ignoreQuestionInput) error {
	command := commands.IgnoreQuestion{RoomID: input.RoomID, MessageID: input.MessageID, Owner: input.Username, AgentName: input.Body.Agent}

	if _, err := mediatr.Send[commands.IgnoreQuestionResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}
