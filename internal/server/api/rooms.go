package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"strings"
	"unicode/utf8"

	"github.com/The127/mediatr"
)

const maxRoomNameRunes = 120

func (apiServer server) listRooms(request requestWith[noBody]) ([]wire.Room, error) {
	result, err := mediatr.Send[queries.ListRoomsResult](request.Context(), apiServer.config.Mediator, queries.ListRooms{})
	if err != nil {
		return nil, err
	}

	return toWireList(result.Rooms, toWireRoom), nil
}

func (apiServer server) openRoom(request requestWith[wire.OpenRoom]) (wire.Room, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return wire.Room{}, err
	}

	input, err := request.readBody()
	if err != nil {
		return wire.Room{}, err
	}

	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > maxRoomNameRunes {
		return wire.Room{}, badRequest("give the room a name of up to 120 characters")
	}

	command := commands.OpenRoom{Name: name, OpenedBy: username}

	result, err := mediatr.Send[commands.OpenRoomResult](request.Context(), apiServer.config.Mediator, command)
	if err != nil {
		return wire.Room{}, err
	}

	return toWireRoom(result.Room), nil
}
