package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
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

func (s server) listRooms(w http.ResponseWriter, r *http.Request, _ string) {
	result, err := mediatr.Send[queries.ListRoomsResult](r.Context(), s.mediator, queries.ListRooms{})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, toWireRooms(result.Rooms))
}

func (s server) openRoom(w http.ResponseWriter, r *http.Request, username string) {
	var input struct{ Name string }
	if !readJSON(w, r, &input) {
		return
	}

	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > maxRoomNameRunes {
		http.Error(w, "give the room a name of up to 120 characters", http.StatusBadRequest)
		return
	}

	result, err := mediatr.Send[commands.OpenRoomResult](r.Context(), s.mediator, commands.OpenRoom{Name: name, OpenedBy: username})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, toWireRoom(result.Room))
}

func (s server) readMessages(w http.ResponseWriter, r *http.Request, _ string) {
	roomID, ok := pathID(w, r, "room")
	if !ok {
		return
	}

	afterID, ok := afterParameter(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), longPoll)
	defer cancel()

	result, err := mediatr.Send[queries.WaitMessagesResult](ctx, s.mediator, queries.WaitMessages{RoomID: roomID, After: afterID})
	// A reader that went away is not a failure.
	if r.Context().Err() != nil {
		return
	}

	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		writeError(w, err)
		return
	}

	writeJSON(w, toWireMessages(result.Messages))
}

func (s server) postMessage(w http.ResponseWriter, r *http.Request, username string) {
	roomID, ok := pathID(w, r, "room")
	if !ok {
		return
	}

	text, ok := readText(w, r)
	if !ok {
		return
	}

	command := commands.PostMessage{RoomID: roomID, Author: username, Text: text}

	result, err := mediatr.Send[commands.PostMessageResult](r.Context(), s.mediator, command)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, toWireMessage(result.Message))
}
