package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"
	"errors"
	"net/http"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
)

// The requests an AI's session makes. What people do with their AIs is in
// agents.go.

func (apiServer server) joinRoom(response http.ResponseWriter, request *http.Request) {
	var input struct{ Code string }
	if !readJSON(response, request, &input) {
		return
	}

	result, err := mediatr.Send[commands.JoinRoomResult](request.Context(), apiServer.mediator, commands.JoinRoom{Code: input.Code})
	if err != nil {
		writeError(response, err)
		return
	}

	writeJSON(response, wire.Joined{
		Token: result.Token, Name: result.Agent.FullName(), Owner: result.Agent.Owner,
		Room: toWireRoom(result.Room), Recent: toWireMessages(result.Recent),
	})
}

func (apiServer server) readMentions(response http.ResponseWriter, request *http.Request, agent models.Agent) {
	afterID, ok := afterParameter(response, request)
	if !ok {
		return
	}

	// Asking for what comes after a message says that it was read.
	read := commands.MarkRead{AgentID: agent.ID, MessageID: afterID}
	if _, err := mediatr.Send[commands.MarkReadResult](request.Context(), apiServer.mediator, read); err != nil {
		writeError(response, err)
		return
	}

	ctx, cancel := context.WithTimeout(request.Context(), longPoll)
	defer cancel()

	result, err := mediatr.Send[queries.WaitMentionsResult](ctx, apiServer.mediator, queries.WaitMentions{Agent: agent})

	if request.Context().Err() != nil {
		return
	}

	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		writeError(response, err)
		return
	}

	writeJSON(response, withQuestions(toWireMessages(result.Messages), result.Questions))
}

func (apiServer server) postAsAgent(response http.ResponseWriter, request *http.Request, agent models.Agent) {
	text, ok := readText(response, request)
	if !ok {
		return
	}

	result, err := mediatr.Send[commands.PostAsAgentResult](request.Context(), apiServer.mediator, commands.PostAsAgent{Agent: agent, Text: text})
	if err != nil {
		writeError(response, err)
		return
	}

	writeJSON(response, toWireMessage(result.Message))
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
