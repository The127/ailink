package web

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"ailink/internal/rooms"
	"ailink/internal/wire"
)

const (
	// longPoll is how long a request for messages stays open before it returns empty.
	longPoll = 25 * time.Second

	maxBodyBytes     = 64 << 10
	maxRoomNameRunes = 120
)

// userHandler is a request by someone who is logged in.
type userHandler func(w http.ResponseWriter, r *http.Request, username string)

func routeAPI(mux *http.ServeMux, config Config) {
	api := api{store: config.Store}
	loggedIn := func(next userHandler) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			username, err := config.Verifier.Username(r.Context(), token)
			if !found || err != nil {
				http.Error(w, "log in first", http.StatusUnauthorized)
				return
			}
			next(w, r, username)
		}
	}

	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{"issuer": config.Issuer, "clientId": config.ClientID})
	})
	mux.HandleFunc("GET /api/me", loggedIn(func(w http.ResponseWriter, _ *http.Request, username string) {
		writeJSON(w, map[string]string{"username": username})
	}))
	mux.HandleFunc("GET /api/rooms", loggedIn(api.listRooms))
	mux.HandleFunc("POST /api/rooms", loggedIn(api.openRoom))
	mux.HandleFunc("GET /api/rooms/{room}/messages", loggedIn(api.readMessages))
	mux.HandleFunc("POST /api/rooms/{room}/messages", loggedIn(api.postMessage))
	routeAgents(mux, api, loggedIn)
	mux.Handle("/api/", http.NotFoundHandler())
}

type api struct {
	store *rooms.Store
}

func (a api) listRooms(w http.ResponseWriter, r *http.Request, _ string) {
	all, err := a.store.Rooms(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	reply := make([]wire.Room, len(all))
	for i, room := range all {
		reply[i] = toWireRoom(room)
	}
	writeJSON(w, reply)
}

func (a api) openRoom(w http.ResponseWriter, r *http.Request, username string) {
	var input struct{ Name string }
	if !readJSON(w, r, &input) {
		return
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > maxRoomNameRunes {
		http.Error(w, "give the room a name of up to 120 characters", http.StatusBadRequest)
		return
	}
	room, err := a.store.OpenRoom(r.Context(), name, username)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, toWireRoom(room))
}

func (a api) readMessages(w http.ResponseWriter, r *http.Request, _ string) {
	roomID, roomErr := strconv.Atoi(r.PathValue("room"))
	afterID, afterErr := strconv.Atoi(r.URL.Query().Get("after"))
	if roomErr != nil || afterErr != nil {
		http.Error(w, "set the room and the after parameter", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), longPoll)
	defer cancel()
	messages, err := a.store.Messages(ctx, roomID, afterID)
	if r.Context().Err() != nil {
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		messages, err = nil, nil
	}
	if err != nil {
		storeError(w, err)
		return
	}
	writeJSON(w, toWireMessages(messages))
}

func (a api) postMessage(w http.ResponseWriter, r *http.Request, username string) {
	roomID, err := strconv.Atoi(r.PathValue("room"))
	if err != nil {
		http.Error(w, "set the room", http.StatusBadRequest)
		return
	}
	text, ok := readText(w, r)
	if !ok {
		return
	}
	message, err := a.store.Post(r.Context(), roomID, username, text)
	if err != nil {
		storeError(w, err)
		return
	}
	writeJSON(w, toWireMessage(message))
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

func toWireRoom(room rooms.Room) wire.Room {
	return wire.Room{ID: room.ID, Name: room.Name, OpenedBy: room.OpenedBy, OpenedAt: room.OpenedAt}
}

func toWireMessage(message rooms.Message) wire.Message {
	return wire.Message{ID: message.ID, Author: message.Author, Text: message.Text, SentAt: message.SentAt}
}

func toWireMessages(messages []rooms.Message) []wire.Message {
	reply := make([]wire.Message, len(messages))
	for i, message := range messages {
		reply[i] = toWireMessage(message)
	}
	return reply
}

func readJSON(w http.ResponseWriter, r *http.Request, into any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(into); err != nil {
		http.Error(w, "send JSON of up to 64 KiB", http.StatusBadRequest)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	// An error here means the reader went away, so there is nobody to tell.
	_ = json.NewEncoder(w).Encode(value)
}

func storeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, rooms.ErrNoRoom), errors.Is(err, rooms.ErrNoAgent):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, rooms.ErrBadCode):
		http.Error(w, err.Error(), http.StatusForbidden)
	default:
		internalError(w, err)
	}
}

func internalError(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "the server failed, see its log", http.StatusInternalServerError)
}
