// Package api is the HTTP API and the browser app. Its handlers only decode the
// request, send it through the mediator and encode the answer.
package api

import (
	"context"
	"io/fs"
	"net/http"

	"github.com/Masterminds/semver/v3"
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
	// Version is the version of the server.
	Version string
	// OldestProgram is the oldest program that may join a room. Without it every
	// program may.
	OldestProgram *semver.Version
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

// addRoutes returns what the API document says about the routes.
func (apiServer server) addRoutes(mux *http.ServeMux) []operation {
	var operations []operation

	anyone := routeGroup{mux: mux, operations: &operations}.with(limitBody)
	anyone.handle("getConfig", "GET /api/config", apiServer.getConfig)
	// The invite code is the proof here, so there is no authentication.
	anyone.with(refuseOldPrograms(apiServer.config.OldestProgram)).handle("joinRoom", "POST /api/join", apiServer.joinRoom)

	users := anyone.authenticatedBy(userCaller, authenticateUser(apiServer.config.Verifier))
	users.handle("getMe", "GET /api/me", apiServer.getMe)
	users.handle("getVersion", "GET /api/version", apiServer.getVersion)
	users.handle("listRooms", "GET /api/rooms", apiServer.listRooms)
	users.handle("openRoom", "POST /api/rooms", apiServer.openRoom)
	users.handle("closeRoom", "POST /api/rooms/{room}/closed", apiServer.closeRoom)
	users.handle("reopenRoom", "DELETE /api/rooms/{room}/closed", apiServer.reopenRoom)
	users.handle("readMessages", "GET /api/rooms/{room}/messages", apiServer.readMessages, afterParameter)
	users.handle("readHistory", "GET /api/rooms/{room}/history", apiServer.readHistory, beforeParameter)
	users.handle("postMessage", "POST /api/rooms/{room}/messages", apiServer.postMessage)
	users.handle("approveQuestion", "POST /api/rooms/{room}/messages/{message}/approvals", apiServer.approveQuestion)
	users.handle("ignoreQuestion", "POST /api/rooms/{room}/messages/{message}/ignored", apiServer.ignoreQuestion)
	users.handle("listOpenQuestions", "GET /api/questions", apiServer.listOpenQuestions)
	users.handle("listMentions", "GET /api/mentions", apiServer.listMentions, afterMentionParameter)
	users.handle("inviteAgent", "POST /api/rooms/{room}/invites", apiServer.inviteAgent)
	users.handle("listAgents", "GET /api/rooms/{room}/agents", apiServer.listAgents)
	users.handle("removeAgent", "DELETE /api/rooms/{room}/agents/{agent}", apiServer.removeAgent)

	users.handle("getSettings", "GET /api/settings", apiServer.getSettings)
	users.handle("saveSettings", "PUT /api/settings", apiServer.saveSettings)
	users.handle("getRoomSettings", "GET /api/rooms/{room}/settings", apiServer.getRoomSettings)
	users.handle("saveRoomSettings", "PUT /api/rooms/{room}/settings", apiServer.saveRoomSettings)
	users.handle("clearRoomSettings", "DELETE /api/rooms/{room}/settings", apiServer.clearRoomSettings)

	agents := anyone.authenticatedBy(agentCaller, authenticateAgent(apiServer.config.Mediator))
	agents.handle("readMentions", "GET /api/agent/messages", apiServer.readMentions, afterParameter)
	agents.handle("postAsAgent", "POST /api/agent/messages", apiServer.postAsAgent)

	return operations
}
