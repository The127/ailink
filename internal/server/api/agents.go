package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"net/http"
	"regexp"

	"github.com/The127/mediatr"
)

var agentNamePattern = regexp.MustCompile(`^[a-z0-9-]{1,20}$`)

func (s server) inviteAgent(w http.ResponseWriter, r *http.Request, username string) {
	roomID, ok := pathID(w, r, "room")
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
	roomID, ok := pathID(w, r, "room")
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
	roomID, ok := pathID(w, r, "room")
	if !ok {
		return
	}

	agentID, ok := pathID(w, r, "agent")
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
	roomID, ok := pathID(w, r, "room")
	if !ok {
		return
	}

	messageID, ok := pathID(w, r, "message")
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
