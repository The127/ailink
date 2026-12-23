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

func (apiServer server) inviteAgent(request *http.Request) (any, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return nil, err
	}

	roomID, err := pathID(request, "room")
	if err != nil {
		return nil, err
	}

	input, err := readJSON[wire.InviteAgent](request)
	if err != nil {
		return nil, err
	}

	if !agentNamePattern.MatchString(input.Name) {
		return nil, badRequest("name it with up to 20 small letters, digits and hyphens")
	}

	command := commands.InviteAgent{RoomID: roomID, Owner: username, Name: input.Name}

	result, err := mediatr.Send[commands.InviteAgentResult](request.Context(), apiServer.config.Mediator, command)
	if err != nil {
		return nil, err
	}

	return wire.Invite{Code: result.Code, ExpiresAt: result.ExpiresAt}, nil
}

func (apiServer server) listAgents(request *http.Request) (any, error) {
	roomID, err := pathID(request, "room")
	if err != nil {
		return nil, err
	}

	query := queries.ListAgents{RoomID: roomID}

	result, err := mediatr.Send[queries.ListAgentsResult](request.Context(), apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return toWireList(result.Agents, toWireAgent), nil
}

func (apiServer server) removeAgent(request *http.Request) (any, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return nil, err
	}

	roomID, err := pathID(request, "room")
	if err != nil {
		return nil, err
	}

	agentID, err := pathID(request, "agent")
	if err != nil {
		return nil, err
	}

	command := commands.RemoveAgent{RoomID: roomID, AgentID: agentID, Owner: username}
	if _, err := mediatr.Send[commands.RemoveAgentResult](request.Context(), apiServer.config.Mediator, command); err != nil {
		return nil, err
	}

	return struct{}{}, nil
}
