package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"net/http"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
)

func (apiServer server) joinRoom(request *http.Request) (any, error) {
	input, err := readJSON[wire.JoinRoom](request)
	if err != nil {
		return nil, err
	}

	command := commands.JoinRoom{Code: input.Code}

	result, err := mediatr.Send[commands.JoinRoomResult](request.Context(), apiServer.config.Mediator, command)
	if err != nil {
		return nil, err
	}

	return wire.Joined{
		Token:  result.Token,
		Name:   result.Agent.FullName(),
		Owner:  result.Agent.Owner,
		Room:   toWireRoom(result.Room),
		Recent: toWireList(result.Recent, toWireMessage),
	}, nil
}

func (apiServer server) readMentions(request *http.Request) (any, error) {
	agent, err := agentFrom(request.Context())
	if err != nil {
		return nil, err
	}

	afterID, err := afterParameter(request)
	if err != nil {
		return nil, err
	}

	// Asking for what comes after a message says that it was read.
	command := commands.MarkRead{AgentID: agent.ID, MessageID: afterID}
	if _, err := mediatr.Send[commands.MarkReadResult](request.Context(), apiServer.config.Mediator, command); err != nil {
		return nil, err
	}

	query := queries.WaitMentions{Agent: agent}

	result, err := longPoll[queries.WaitMentionsResult](request, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return withQuestions(toWireList(result.Messages, toWireMessage), result.Questions), nil
}

func (apiServer server) postAsAgent(request *http.Request) (any, error) {
	agent, err := agentFrom(request.Context())
	if err != nil {
		return nil, err
	}

	text, err := readText(request)
	if err != nil {
		return nil, err
	}

	command := commands.PostAsAgent{Agent: agent, Text: text}

	result, err := mediatr.Send[commands.PostAsAgentResult](request.Context(), apiServer.config.Mediator, command)
	if err != nil {
		return nil, err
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
