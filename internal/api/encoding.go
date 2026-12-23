package api

import (
	"ailink/internal/models"
	"ailink/internal/queries"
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
func pathID(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.FromString(r.PathValue(name))
	if err != nil {
		http.Error(w, "the "+name+" in the path is not an ID", http.StatusBadRequest)
		return uuid.Nil, false
	}

	return id, true
}

// afterParameter reads the ID of the last message the caller has. A caller
// without one asks from the start.
func afterParameter(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	given := r.URL.Query().Get("after")
	if given == "" {
		return uuid.Nil, true
	}

	id, err := uuid.FromString(given)
	if err != nil {
		http.Error(w, "the after parameter is not an ID", http.StatusBadRequest)
		return uuid.Nil, false
	}

	return id, true
}

func readJSON(w http.ResponseWriter, r *http.Request, into any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(into); err != nil {
		http.Error(w, "send JSON of up to 64 KiB", http.StatusBadRequest)
		return false
	}

	return true
}

func readText(w http.ResponseWriter, r *http.Request) (string, bool) {
	var input struct{ Text string }
	if !readJSON(w, r, &input) {
		return "", false
	}

	if strings.TrimSpace(input.Text) == "" {
		http.Error(w, "write something", http.StatusBadRequest)
		return "", false
	}

	return input.Text, true
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	// An error here means the reader went away, so there is nobody to tell.
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, models.ErrNoSession):
		http.Error(w, err.Error(), http.StatusUnauthorized)
	case errors.Is(err, models.ErrNoRoom), errors.Is(err, models.ErrNoMessage), errors.Is(err, models.ErrNoAgent), errors.Is(err, models.ErrNoQuestion):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, models.ErrApproved):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, models.ErrBadCode):
		http.Error(w, err.Error(), http.StatusForbidden)
	default:
		log.Print(err)
		http.Error(w, "the server failed, see its log", http.StatusInternalServerError)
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
	for _, p := range present {
		reply = append(reply, wire.Agent{ID: p.Agent.ID, Owner: p.Agent.Owner, Name: p.Agent.Name, Connected: p.Connected})
	}

	return reply
}
