// Package api is the HTTP API and the browser app. Its handlers only decode the
// request, send it through the mediator and encode the answer.
package api

import (
	"context"
	"net/http"

	"github.com/The127/mediatr"
)

// Verifier says who a login token belongs to.
type Verifier interface {
	Username(ctx context.Context, token string) (string, error)
}

// Config is what the server needs.
type Config struct {
	Mediator mediatr.Mediator
	Verifier Verifier
	// Issuer, ClientID and Scopes tell the browser where and how to log in.
	Issuer   string
	ClientID string
	Scopes   string
	// UI is the folder with the built browser app.
	UI string
}

// Handler serves the API under /api and the browser app everywhere else.
func Handler(config Config) http.Handler {
	s := server{config: config, mediator: config.Mediator}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/config", s.getConfig)
	mux.HandleFunc("GET /api/me", s.asUser(s.getMe))
	mux.HandleFunc("GET /api/rooms", s.asUser(s.listRooms))
	mux.HandleFunc("POST /api/rooms", s.asUser(s.openRoom))
	mux.HandleFunc("GET /api/rooms/{room}/messages", s.asUser(s.readMessages))
	mux.HandleFunc("POST /api/rooms/{room}/messages", s.asUser(s.postMessage))
	mux.HandleFunc("POST /api/rooms/{room}/messages/{message}/approvals", s.asUser(s.approveQuestion))
	mux.HandleFunc("POST /api/rooms/{room}/invites", s.asUser(s.inviteAgent))
	mux.HandleFunc("GET /api/rooms/{room}/agents", s.asUser(s.listAgents))
	mux.HandleFunc("DELETE /api/rooms/{room}/agents/{agent}", s.asUser(s.removeAgent))
	// The invite code is the proof here, so there is no login.
	mux.HandleFunc("POST /api/join", s.joinRoom)
	mux.HandleFunc("GET /api/agent/messages", s.asAgent(s.readMentions))
	mux.HandleFunc("POST /api/agent/messages", s.asAgent(s.postAsAgent))
	mux.Handle("/api/", http.NotFoundHandler())
	mux.Handle("/", appFiles(config.UI))

	return securityHeaders(config.Issuer, mux)
}

type server struct {
	config   Config
	mediator mediatr.Mediator
}
