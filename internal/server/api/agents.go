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

func (apiServer server) inviteAgent(response http.ResponseWriter, request *http.Request, username string) {
	roomID, ok := pathID(response, request, "room")
	if !ok {
		return
	}

	var input struct{ Name string }
	if !readJSON(response, request, &input) {
		return
	}

	if !agentNamePattern.MatchString(input.Name) {
		http.Error(response, "name it with up to 20 small letters, digits and hyphens", http.StatusBadRequest)
		return
	}

	command := commands.InviteAgent{RoomID: roomID, Owner: username, Name: input.Name}

	result, err := mediatr.Send[commands.InviteAgentResult](request.Context(), apiServer.mediator, command)
	if err != nil {
		writeError(response, err)
		return
	}

	writeJSON(response, wire.Invite{Code: result.Code, ExpiresAt: result.ExpiresAt})
}

func (apiServer server) listAgents(response http.ResponseWriter, request *http.Request, _ string) {
	roomID, ok := pathID(response, request, "room")
	if !ok {
		return
	}

	result, err := mediatr.Send[queries.ListAgentsResult](request.Context(), apiServer.mediator, queries.ListAgents{RoomID: roomID})
	if err != nil {
		writeError(response, err)
		return
	}

	writeJSON(response, toWireAgents(result.Agents))
}

func (apiServer server) removeAgent(response http.ResponseWriter, request *http.Request, username string) {
	roomID, ok := pathID(response, request, "room")
	if !ok {
		return
	}

	agentID, ok := pathID(response, request, "agent")
	if !ok {
		return
	}

	command := commands.RemoveAgent{RoomID: roomID, AgentID: agentID, Owner: username}
	if _, err := mediatr.Send[commands.RemoveAgentResult](request.Context(), apiServer.mediator, command); err != nil {
		writeError(response, err)
		return
	}

	writeJSON(response, struct{}{})
}

func (apiServer server) approveQuestion(response http.ResponseWriter, request *http.Request, username string) {
	roomID, ok := pathID(response, request, "room")
	if !ok {
		return
	}

	messageID, ok := pathID(response, request, "message")
	if !ok {
		return
	}

	var input struct{ Agent string }
	if !readJSON(response, request, &input) {
		return
	}

	command := commands.ApproveQuestion{RoomID: roomID, MessageID: messageID, Owner: username, AgentName: input.Agent}

	result, err := mediatr.Send[commands.ApproveQuestionResult](request.Context(), apiServer.mediator, command)
	if err != nil {
		writeError(response, err)
		return
	}

	writeJSON(response, toWireMessage(result.Message))
}
