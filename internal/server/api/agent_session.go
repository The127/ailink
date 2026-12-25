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

type readMentionsInput struct {
	AsAgent
	AfterMessage
}

type readEarlierMessagesInput struct {
	AsAgent

	// Before is required, because the newest messages may hold what the AI hasn't read yet.
	Before uuid.UUID `query:"before" required:"true" doc:"The firstMessageId of the last answer, or the one from joining."`
}

type postAsAgentInput struct {
	AsAgent
	WithBody[wire.PostAsAgent]
}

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
		Recent: withImages(withQuotes(withQuestions(toWireList(result.Recent, toWireMessage), result.Questions), result.Answered), result.Images),

		FirstMessageID: result.FirstMessageID,
		PrivateRecent:  toWireList(result.PrivateRecent, toWirePrivateMessage(result.Agent)),
		ImportSummary:  result.ImportSummary,
	}, nil
}

func (apiServer server) readMentions(ctx context.Context, input *readMentionsInput) ([]wire.Message, error) {
	// Asking for what comes after a message says that it was read.
	command := commands.MarkRead{SessionID: input.Agent.SessionID, MessageID: input.After}
	if _, err := mediatr.Send[commands.MarkReadResult](ctx, apiServer.config.Mediator, command); err != nil {
		return nil, err
	}

	query := queries.WaitMentions{SessionID: input.Agent.SessionID, RoomID: input.Agent.RoomID}

	result, err := longPoll[queries.WaitMentionsResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return withImages(withQuotes(withQuestions(toWireList(result.Messages, toWireMessage), result.Questions), result.Answered), result.Images), nil
}

// readEarlierMessages doesn't mark anything as read, so the AI still gets what
// it hasn't read from readMentions.
func (apiServer server) readEarlierMessages(ctx context.Context, input *readEarlierMessagesInput) (wire.EarlierMessages, error) {
	query := queries.ReadEarlier{SessionID: input.Agent.SessionID, Before: input.Before}

	result, err := mediatr.Send[queries.ReadEarlierResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return wire.EarlierMessages{}, err
	}

	return wire.EarlierMessages{
		Messages:       withImages(withQuotes(withQuestions(toWireList(result.Messages, toWireMessage), result.Questions), result.Answered), result.Images),
		HasOlder:       result.HasOlder,
		FirstMessageID: result.FirstMessageID,
	}, nil
}

func (apiServer server) postAsAgent(ctx context.Context, input *postAsAgentInput) (wire.Message, error) {
	command := commands.PostAsAgent{
		SessionID: input.Agent.SessionID, Text: input.Body.Text, Choices: input.Body.Choices, RepliesTo: input.Body.ReplyTo,
		Images: toNewImages(input.Body.Images),
	}

	result, err := mediatr.Send[commands.PostAsAgentResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Message{}, err
	}

	message := withQuote(toWireMessage(result.Message), result.Answered)

	return withImages([]wire.Message{message}, result.Images)[0], nil
}

// withQuestions puts each approved question next to its approval, for the AI
// that may now answer it, and each question of the AI next to its answer.
func withQuestions(messages []wire.Message, questions map[uuid.UUID]models.Message) []wire.Message {
	for index, message := range messages {
		if message.Answer != nil {
			messages[index].Answer.Question = questions[message.Answer.MessageID].Text
		}

		if message.Approval == nil {
			continue
		}

		if question, found := questions[message.Approval.MessageID]; found {
			messages[index].Approval.Question = &wire.Question{From: question.Author, Text: question.Text, ReplyTo: toWireReply(question)}
		}
	}

	return messages
}
