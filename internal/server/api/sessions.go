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

func (s server) joinRoom(w http.ResponseWriter, r *http.Request) {
	var input struct{ Code string }
	if !readJSON(w, r, &input) {
		return
	}

	result, err := mediatr.Send[commands.JoinRoomResult](r.Context(), s.mediator, commands.JoinRoom{Code: input.Code})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, wire.Joined{
		Token: result.Token, Name: result.Agent.FullName(), Owner: result.Agent.Owner,
		Room: toWireRoom(result.Room), Recent: toWireMessages(result.Recent),
	})
}

func (s server) readMentions(w http.ResponseWriter, r *http.Request, agent models.Agent) {
	afterID, ok := afterParameter(w, r)
	if !ok {
		return
	}

	// Asking for what comes after a message says that it was read.
	read := commands.MarkRead{AgentID: agent.ID, MessageID: afterID}
	if _, err := mediatr.Send[commands.MarkReadResult](r.Context(), s.mediator, read); err != nil {
		writeError(w, err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), longPoll)
	defer cancel()

	result, err := mediatr.Send[queries.WaitMentionsResult](ctx, s.mediator, queries.WaitMentions{Agent: agent})

	if r.Context().Err() != nil {
		return
	}

	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		writeError(w, err)
		return
	}

	writeJSON(w, withQuestions(toWireMessages(result.Messages), result.Questions))
}

func (s server) postAsAgent(w http.ResponseWriter, r *http.Request, agent models.Agent) {
	text, ok := readText(w, r)
	if !ok {
		return
	}

	result, err := mediatr.Send[commands.PostAsAgentResult](r.Context(), s.mediator, commands.PostAsAgent{Agent: agent, Text: text})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, toWireMessage(result.Message))
}

// withQuestions puts each approved question next to its approval, for the AI
// that may now answer it.
func withQuestions(messages []wire.Message, questions map[uuid.UUID]models.Message) []wire.Message {
	for i, message := range messages {
		if message.Approval == nil {
			continue
		}

		if question, found := questions[message.Approval.MessageID]; found {
			messages[i].Approval.Question = &wire.Question{From: question.Author, Text: question.Text}
		}
	}

	return messages
}
