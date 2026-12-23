package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/The127/mediatr"
)

const (
	// longPoll is how long a request for messages stays open before it returns empty.
	longPoll         = 25 * time.Second
	maxRoomNameRunes = 120
)

func (apiServer server) listRooms(response http.ResponseWriter, request *http.Request, _ string) {
	result, err := mediatr.Send[queries.ListRoomsResult](request.Context(), apiServer.mediator, queries.ListRooms{})
	if err != nil {
		writeError(response, err)
		return
	}

	writeJSON(response, toWireRooms(result.Rooms))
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

func (apiServer server) readMessages(response http.ResponseWriter, request *http.Request, _ string) {
	roomID, ok := pathID(response, request, "room")
	if !ok {
		return
	}

	afterID, ok := afterParameter(response, request)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(request.Context(), longPoll)
	defer cancel()

	result, err := mediatr.Send[queries.WaitMessagesResult](ctx, apiServer.mediator, queries.WaitMessages{RoomID: roomID, After: afterID})
	// A reader that went away is not a failure.
	if request.Context().Err() != nil {
		return
	}

	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		writeError(response, err)
		return
	}

	writeJSON(response, toWireMessages(result.Messages))
}

func (apiServer server) postMessage(response http.ResponseWriter, request *http.Request, username string) {
	roomID, ok := pathID(response, request, "room")
	if !ok {
		return
	}

	text, ok := readText(response, request)
	if !ok {
		return
	}

	command := commands.PostMessage{RoomID: roomID, Author: username, Text: text}

	result, err := mediatr.Send[commands.PostMessageResult](request.Context(), apiServer.mediator, command)
	if err != nil {
		writeError(response, err)
		return
	}

	writeJSON(response, toWireMessage(result.Message))
}
