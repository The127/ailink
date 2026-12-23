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

func (apiServer server) listRooms(response http.ResponseWriter, request *http.Request, _ string) {
	result, err := mediatr.Send[queries.ListRoomsResult](request.Context(), apiServer.mediator, queries.ListRooms{})
	if err != nil {
		writeError(response, err)
		return
	}

	writeJSON(response, toWireList(result.Rooms, toWireRoom))
}

func (apiServer server) openRoom(response http.ResponseWriter, request *http.Request, username string) {
	var input wire.OpenRoom
	if !readJSON(response, request, &input) {
		return
	}

	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > maxRoomNameRunes {
		http.Error(response, "give the room a name of up to 120 characters", http.StatusBadRequest)
		return
	}

	result, err := mediatr.Send[commands.OpenRoomResult](request.Context(), apiServer.mediator, commands.OpenRoom{Name: name, OpenedBy: username})
	if err != nil {
		writeError(response, err)
		return
	}

	writeJSON(response, toWireRoom(result.Room))
}
