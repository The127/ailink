package api

import (
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
)

const maxBodyBytes = 64 << 10

// pathID reads an ID from the path.
func pathID(response http.ResponseWriter, request *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.FromString(request.PathValue(name))
	if err != nil {
		http.Error(response, "the "+name+" in the path is not an ID", http.StatusBadRequest)
		return uuid.Nil, false
	}

	return id, true
}

// afterParameter reads the ID of the last message the caller has. A caller
// without one asks from the start.
func afterParameter(response http.ResponseWriter, request *http.Request) (uuid.UUID, bool) {
	given := request.URL.Query().Get("after")
	if given == "" {
		return uuid.Nil, true
	}

	id, err := uuid.FromString(given)
	if err != nil {
		http.Error(response, "the after parameter is not an ID", http.StatusBadRequest)
		return uuid.Nil, false
	}

	return id, true
}

func readJSON(response http.ResponseWriter, request *http.Request, into any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(response, request.Body, maxBodyBytes)).Decode(into); err != nil {
		http.Error(response, "send JSON of up to 64 KiB", http.StatusBadRequest)
		return false
	}

	return true
}

func readText(response http.ResponseWriter, request *http.Request) (string, bool) {
	var input struct{ Text string }
	if !readJSON(response, request, &input) {
		return "", false
	}

	if strings.TrimSpace(input.Text) == "" {
		http.Error(response, "write something", http.StatusBadRequest)
		return "", false
	}

	return input.Text, true
}

func writeJSON(response http.ResponseWriter, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.Header().Set("Cache-Control", "no-store")
	// An error here means the reader went away, so there is nobody to tell.
	_ = json.NewEncoder(response).Encode(value)
}

func writeError(response http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, models.ErrNoRoom), errors.Is(err, models.ErrNoMessage), errors.Is(err, models.ErrNoAgent), errors.Is(err, models.ErrNoQuestion):
		http.Error(response, err.Error(), http.StatusNotFound)
	case errors.Is(err, models.ErrApproved):
		http.Error(response, err.Error(), http.StatusConflict)
	case errors.Is(err, models.ErrBadCode):
		http.Error(response, err.Error(), http.StatusForbidden)
	default:
		log.Print(err)
		http.Error(response, "the server failed, see its log", http.StatusInternalServerError)
	}
}

func toWireRoom(room models.Room) wire.Room {
	return wire.Room{ID: room.ID, Name: room.Name, OpenedBy: room.OpenedBy, OpenedAt: room.OpenedAt}
}

func toWireRooms(rooms []models.Room) []wire.Room {
	reply := make([]wire.Room, 0, len(rooms))
	for _, room := range rooms {
		reply = append(reply, toWireRoom(room))
	}

	return reply
}

func toWireMessage(message models.Message) wire.Message {
	result := wire.Message{ID: message.ID, Author: message.Author, Text: message.Text, SentAt: message.SentAt}
	if message.Approves != nil && message.ApprovesFor != nil {
		result.Approval = &wire.Approval{MessageID: *message.Approves, Agent: *message.ApprovesFor}
	}

	if message.Event != nil {
		result.Event = *message.Event
	}

	return result
}

func toWireMessages(messages []models.Message) []wire.Message {
	reply := make([]wire.Message, 0, len(messages))
	for _, message := range messages {
		reply = append(reply, toWireMessage(message))
	}

	return reply
}

func toWireAgents(present []queries.Presence) []wire.Agent {
	reply := make([]wire.Agent, 0, len(present))
	for _, presence := range present {
		reply = append(reply, wire.Agent{ID: presence.Agent.ID, Owner: presence.Agent.Owner, Name: presence.Agent.Name, Connected: presence.Connected})
	}

	return reply
}
