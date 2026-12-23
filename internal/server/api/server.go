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
	mux := http.NewServeMux()
	server{config: config}.addRoutes(mux)
	mux.Handle("/api/", http.NotFoundHandler())
	mux.Handle("/", appFiles(config.UI))

	return securityHeaders(config.Issuer)(mux)
}

type server struct {
	config Config
}

func (apiServer server) addRoutes(mux *http.ServeMux) {
	anyone := routeGroup{mux: mux}.with(limitBody)
	anyone.handle("GET /api/config", apiServer.getConfig)
	// The invite code is the proof here, so there is no authentication.
	anyone.handle("POST /api/join", apiServer.joinRoom)

	users := anyone.with(authenticateUser(apiServer.config.Verifier))
	users.handle("GET /api/me", apiServer.getMe)
	users.handle("GET /api/rooms", apiServer.listRooms)
	users.handle("POST /api/rooms", apiServer.openRoom)
	users.handle("GET /api/rooms/{room}/messages", apiServer.readMessages)
	users.handle("POST /api/rooms/{room}/messages", apiServer.postMessage)
	users.handle("POST /api/rooms/{room}/messages/{message}/approvals", apiServer.approveQuestion)
	users.handle("POST /api/rooms/{room}/invites", apiServer.inviteAgent)
	users.handle("GET /api/rooms/{room}/agents", apiServer.listAgents)
	users.handle("DELETE /api/rooms/{room}/agents/{agent}", apiServer.removeAgent)

	agents := anyone.with(authenticateAgent(apiServer.config.Mediator))
	agents.handle("GET /api/agent/messages", apiServer.readMentions)
	agents.handle("POST /api/agent/messages", apiServer.postAsAgent)
}
