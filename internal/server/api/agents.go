package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"regexp"

	"github.com/The127/mediatr"
)

var agentNamePattern = regexp.MustCompile(`^[a-z0-9-]{1,20}$`)

func (apiServer server) inviteAgent(request requestWith[wire.InviteAgent]) (wire.Invite, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return wire.Invite{}, err
	}

	roomID, err := request.pathID("room")
	if err != nil {
		return wire.Invite{}, err
	}

	input, err := request.readBody()
	if err != nil {
		return wire.Invite{}, err
	}

	if !agentNamePattern.MatchString(input.Name) {
		return wire.Invite{}, badRequest("name it with up to 20 small letters, digits and hyphens")
	}

	command := commands.InviteAgent{RoomID: roomID, Owner: username, Name: input.Name}

	result, err := mediatr.Send[commands.InviteAgentResult](request.Context(), apiServer.config.Mediator, command)
	if err != nil {
		return wire.Invite{}, err
	}

	return wire.Invite{Code: result.Code, ExpiresAt: result.ExpiresAt}, nil
}

func (apiServer server) listAgents(request requestWith[noBody]) ([]wire.Agent, error) {
	roomID, err := request.pathID("room")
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

func (apiServer server) removeAgent(request requestWith[noBody]) (struct{}, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return struct{}{}, err
	}

	roomID, err := request.pathID("room")
	if err != nil {
		return struct{}{}, err
	}

	agentID, err := request.pathID("agent")
	if err != nil {
		return struct{}{}, err
	}

	command := commands.RemoveAgent{RoomID: roomID, AgentID: agentID, Owner: username}
	if _, err := mediatr.Send[commands.RemoveAgentResult](request.Context(), apiServer.config.Mediator, command); err != nil {
		return struct{}{}, err
	}

	return struct{}{}, nil
}
