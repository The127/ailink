package web

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"ailink/internal/rooms"
	"ailink/internal/wire"
)

var agentNamePattern = regexp.MustCompile(`^[a-z0-9-]{1,20}$`)

// agentHandler is a request by an AI session in a room.
type agentHandler func(w http.ResponseWriter, r *http.Request, agent rooms.Agent)

func routeAgents(mux *http.ServeMux, a api, loggedIn func(userHandler) http.HandlerFunc) {
	asAgent := func(next agentHandler) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			agent, err := a.store.AgentByToken(r.Context(), token)
			if !found || errors.Is(err, rooms.ErrNoAgent) {
				http.Error(w, "join with an invite code first", http.StatusUnauthorized)
				return
			}
			if err != nil {
				internalError(w, err)
				return
			}
			next(w, r, agent)
		}
	}

	mux.HandleFunc("POST /api/rooms/{room}/invites", loggedIn(a.invite))
	mux.HandleFunc("GET /api/rooms/{room}/agents", loggedIn(a.listAgents))
	mux.HandleFunc("DELETE /api/rooms/{room}/agents/{agent}", loggedIn(a.removeAgent))
	// The invite code is the proof here, so there is no login.
	mux.HandleFunc("POST /api/join", a.join)
	mux.HandleFunc("GET /api/agent/messages", asAgent(a.readMentions))
	mux.HandleFunc("POST /api/agent/messages", asAgent(a.postAsAgent))
}

func (a api) invite(w http.ResponseWriter, r *http.Request, username string) {
	roomID, err := strconv.Atoi(r.PathValue("room"))
	if err != nil {
		http.Error(w, "set the room", http.StatusBadRequest)
		return
	}
	var input struct{ Name string }
	if !readJSON(w, r, &input) {
		return
	}
	if !agentNamePattern.MatchString(input.Name) {
		http.Error(w, "name it with up to 20 small letters, digits and hyphens", http.StatusBadRequest)
		return
	}
	code, expiresAt, err := a.store.Invite(r.Context(), roomID, username, input.Name)
	if err != nil {
		storeError(w, err)
		return
	}
	writeJSON(w, wire.Invite{Code: code, ExpiresAt: expiresAt})
}

func (a api) listAgents(w http.ResponseWriter, r *http.Request, _ string) {
	roomID, err := strconv.Atoi(r.PathValue("room"))
	if err != nil {
		http.Error(w, "set the room", http.StatusBadRequest)
		return
	}
	present, err := a.store.Agents(r.Context(), roomID)
	if err != nil {
		storeError(w, err)
		return
	}
	reply := make([]wire.Agent, len(present))
	for i, p := range present {
		reply[i] = wire.Agent{ID: p.Agent.ID, Owner: p.Agent.Owner, Name: p.Agent.Name, Connected: p.Connected}
	}
	writeJSON(w, reply)
}

func (a api) removeAgent(w http.ResponseWriter, r *http.Request, username string) {
	roomID, roomErr := strconv.Atoi(r.PathValue("room"))
	agentID, agentErr := strconv.Atoi(r.PathValue("agent"))
	if roomErr != nil || agentErr != nil {
		http.Error(w, "set the room and the AI", http.StatusBadRequest)
		return
	}
	if err := a.store.RemoveAgent(r.Context(), roomID, agentID, username); err != nil {
		storeError(w, err)
		return
	}
	writeJSON(w, struct{}{})
}

func (a api) join(w http.ResponseWriter, r *http.Request) {
	var input struct{ Code string }
	if !readJSON(w, r, &input) {
		return
	}
	joined, err := a.store.Join(r.Context(), input.Code)
	if err != nil {
		storeError(w, err)
		return
	}
	writeJSON(w, wire.Joined{Token: joined.Token, Name: joined.Agent.FullName(), Owner: joined.Agent.Owner,
		Room: toWireRoom(joined.Room), Recent: toWireMessages(joined.Recent)})
}

func (a api) readMentions(w http.ResponseWriter, r *http.Request, agent rooms.Agent) {
	afterID, err := strconv.Atoi(r.URL.Query().Get("after"))
	if err != nil {
		http.Error(w, "set the after parameter", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), longPoll)
	defer cancel()
	messages, err := a.store.Mentions(ctx, agent, afterID)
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

func (a api) postAsAgent(w http.ResponseWriter, r *http.Request, agent rooms.Agent) {
	text, ok := readText(w, r)
	if !ok {
		return
	}
	message, err := a.store.PostAsAgent(r.Context(), agent, text)
	if err != nil {
		storeError(w, err)
		return
	}
	writeJSON(w, toWireMessage(message))
}
