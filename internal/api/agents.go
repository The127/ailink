package api

import (
	"ailink/internal/commands"
	"ailink/internal/models"
	"ailink/internal/queries"
	"ailink/internal/wire"
	"context"
	"errors"
	"net/http"
	"regexp"

	"github.com/The127/mediatr"
)

var agentNamePattern = regexp.MustCompile(`^[a-z0-9-]{1,20}$`)

func (s server) inviteAgent(w http.ResponseWriter, r *http.Request, username string) {
	roomID, ok := pathNumber(w, r, "room")
	if !ok {
		return
	}

	var input struct{ Name string }
	if !readJSON(w, r, &input) {
		return
	}

	if !agentNamePattern.MatchString(input.Name) {
		http.Error(w, "name it with up to 20 small letters, digits and hyphens", http.StatusBadRequest)
		return
	}

	command := commands.InviteAgent{RoomID: roomID, Owner: username, Name: input.Name}

	result, err := mediatr.Send[commands.InviteAgentResult](r.Context(), s.mediator, command)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, wire.Invite{Code: result.Code, ExpiresAt: result.ExpiresAt})
}

func (s server) listAgents(w http.ResponseWriter, r *http.Request, _ string) {
	roomID, ok := pathNumber(w, r, "room")
	if !ok {
		return
	}

	result, err := mediatr.Send[queries.ListAgentsResult](r.Context(), s.mediator, queries.ListAgents{RoomID: roomID})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, toWireAgents(result.Agents))
}

func (s server) removeAgent(w http.ResponseWriter, r *http.Request, username string) {
	roomID, ok := pathNumber(w, r, "room")
	if !ok {
		return
	}

	agentID, ok := pathNumber(w, r, "agent")
	if !ok {
		return
	}

	command := commands.RemoveAgent{RoomID: roomID, AgentID: agentID, Owner: username}
	if _, err := mediatr.Send[commands.RemoveAgentResult](r.Context(), s.mediator, command); err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, struct{}{})
}

func (s server) approveQuestion(w http.ResponseWriter, r *http.Request, username string) {
	roomID, ok := pathNumber(w, r, "room")
	if !ok {
		return
	}

	messageID, ok := pathNumber(w, r, "message")
	if !ok {
		return
	}

	var input struct{ Agent string }
	if !readJSON(w, r, &input) {
		return
	}

	command := commands.ApproveQuestion{RoomID: roomID, MessageID: messageID, Owner: username, AgentName: input.Agent}

	result, err := mediatr.Send[commands.ApproveQuestionResult](r.Context(), s.mediator, command)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, toWireMessage(result.Message))
}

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

	messages := toWireMessages(result.Messages)
	for i, message := range messages {
		if message.Approval == nil {
			continue
		}

		if question, found := result.Questions[message.Approval.MessageID]; found {
			messages[i].Approval.Question = &wire.Question{From: question.Author, Text: question.Text}
		}
	}

	writeJSON(w, messages)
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
