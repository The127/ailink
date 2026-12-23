// Package api is the HTTP API and the browser app. Its handlers only decode the
// request, send it through the mediator and encode the answer.
package api

import (
	"context"
	"io/fs"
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
	// UI is the built browser app.
	UI fs.FS
}

// Handler serves the API under /api and the browser app everywhere else.
func Handler(config Config) http.Handler {
	apiServer := server{config: config, mediator: config.Mediator}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/config", apiServer.getConfig)
	mux.HandleFunc("GET /api/me", apiServer.asUser(apiServer.getMe))
	mux.HandleFunc("GET /api/rooms", apiServer.asUser(apiServer.listRooms))
	mux.HandleFunc("POST /api/rooms", apiServer.asUser(apiServer.openRoom))
	mux.HandleFunc("GET /api/rooms/{room}/messages", apiServer.asUser(apiServer.readMessages))
	mux.HandleFunc("POST /api/rooms/{room}/messages", apiServer.asUser(apiServer.postMessage))
	mux.HandleFunc("POST /api/rooms/{room}/messages/{message}/approvals", apiServer.asUser(apiServer.approveQuestion))
	mux.HandleFunc("POST /api/rooms/{room}/invites", apiServer.asUser(apiServer.inviteAgent))
	mux.HandleFunc("GET /api/rooms/{room}/agents", apiServer.asUser(apiServer.listAgents))
	mux.HandleFunc("DELETE /api/rooms/{room}/agents/{agent}", apiServer.asUser(apiServer.removeAgent))
	// The invite code is the proof here, so there is no login.
	mux.HandleFunc("POST /api/join", apiServer.joinRoom)
	mux.HandleFunc("GET /api/agent/messages", apiServer.asAgent(apiServer.readMentions))
	mux.HandleFunc("POST /api/agent/messages", apiServer.asAgent(apiServer.postAsAgent))
	mux.Handle("/api/", http.NotFoundHandler())
	mux.Handle("/", appFiles(config.UI))

	return securityHeaders(config.Issuer, mux)
}

type server struct {
	config   Config
	mediator mediatr.Mediator
}
