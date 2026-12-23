package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/The127/mediatr"
)

const maxRoomNameRunes = 120

func (apiServer server) listRooms(request *http.Request) (any, error) {
	result, err := mediatr.Send[queries.ListRoomsResult](request.Context(), apiServer.config.Mediator, queries.ListRooms{})
	if err != nil {
		return nil, err
	}

	return toWireList(result.Rooms, toWireRoom), nil
}

func (apiServer server) openRoom(request *http.Request) (any, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return nil, err
	}

	input, err := readJSON[wire.OpenRoom](request)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > maxRoomNameRunes {
		return nil, badRequest("give the room a name of up to 120 characters")
	}

	command := commands.OpenRoom{Name: name, OpenedBy: username}

	result, err := mediatr.Send[commands.OpenRoomResult](request.Context(), apiServer.config.Mediator, command)
	if err != nil {
		return nil, err
	}

	return toWireRoom(result.Room), nil
}
