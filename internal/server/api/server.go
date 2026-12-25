// Package api is the HTTP API and the browser app. Its handlers only decode the
// request, send it through the mediator and encode the answer.
package api

import (
	"context"
	"io/fs"
	"net/http"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/The127/mediatr"
	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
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
	router := chi.NewRouter()
	router.Use(securityHeaders(config.Issuer), middleware.GetHead)
	server{config: config}.addRoutes(router)
	router.MethodNotAllowed(http.NotFound)

	app := appFiles(config.UI)

	router.NotFound(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/api" || strings.HasPrefix(request.URL.Path, "/api/") {
			http.NotFound(response, request)
			return
		}

		app.ServeHTTP(response, request)
	})

	return router
}

type server struct {
	config Config
}

// addRoutes returns the API that it adds to the router.
func (apiServer server) addRoutes(router chi.Router) huma.API {
	anyone := newAPI(router)
	handle(anyone, "getConfig", "GET /api/config", apiServer.getConfig)
	// The invite code is the proof here, so there is no authentication.
	handle(anyone, "joinRoom", "POST /api/join", apiServer.joinRoom, refuseOldPrograms(anyone, apiServer.config.OldestProgram))

	users := authenticatedBy(anyone, userCaller, authenticateUser(anyone, apiServer.config.Verifier, apiServer.config.Mediator))
	handle(users, "getMe", "GET /api/me", apiServer.getMe)
	handle(users, "getVersion", "GET /api/version", apiServer.getVersion)
	handle(users, "checkUsername", "GET /api/username-check", apiServer.checkUsername)
	handle(users, "listRooms", "GET /api/rooms", apiServer.listRooms)
	handle(users, "openRoom", "POST /api/rooms", apiServer.openRoom)
	handleSilently(users, "deleteRoom", "DELETE /api/rooms/{room}", apiServer.deleteRoom)
	handle(users, "renameRoom", "PUT /api/rooms/{room}/name", apiServer.renameRoom)
	handle(users, "closeRoom", "POST /api/rooms/{room}/closed", apiServer.closeRoom)
	handle(users, "reopenRoom", "DELETE /api/rooms/{room}/closed", apiServer.reopenRoom)
	handle(users, "listMembers", "GET /api/rooms/{room}/members", apiServer.listMembers)
	handle(users, "suggestPeople", "GET /api/rooms/{room}/suggested-people", apiServer.suggestPeople)
	handle(users, "invitePerson", "POST /api/rooms/{room}/members", apiServer.invitePerson)
	handleSilently(users, "removeMember", "DELETE /api/rooms/{room}/members/{member}", apiServer.removeMember)
	handleSilently(users, "handOverRoom", "POST /api/rooms/{room}/handover", apiServer.handOverRoom)
	handleSilently(users, "takeOverRoom", "POST /api/rooms/{room}/takeover", apiServer.takeOverRoom)
	handle(users, "readMessages", "GET /api/rooms/{room}/messages", apiServer.readMessages)
	handle(users, "readHistory", "GET /api/rooms/{room}/history", apiServer.readHistory)
	handleMarkdownFile(users, "exportRoom", "GET /api/rooms/{room}/export", apiServer.exportRoom)
	handleWithImages(users, "postMessage", "POST /api/rooms/{room}/messages", apiServer.postMessage)
	handleImage(users, "readImage", "GET /api/rooms/{room}/messages/{message}/images/{image}", apiServer.readImage)
	handleSilently(users, "deleteMessage", "DELETE /api/rooms/{room}/messages/{message}", apiServer.deleteMessage)
	handle(users, "listOwnImages", "GET /api/images", apiServer.listOwnImages)
	handleImage(users, "readOwnImage", "GET /api/images/{image}", apiServer.readOwnImage)
	handleSilently(users, "deleteOwnImage", "DELETE /api/images/{image}", apiServer.deleteOwnImage)
	handle(users, "approveQuestion", "POST /api/rooms/{room}/messages/{message}/approvals", apiServer.approveQuestion)
	handle(users, "answerQuestion", "POST /api/rooms/{room}/messages/{message}/answers", apiServer.answerQuestion)
	handleSilently(users, "ignoreQuestion", "POST /api/rooms/{room}/messages/{message}/ignored", apiServer.ignoreQuestion)
	handleSilently(users, "markRoomRead", "POST /api/rooms/{room}/messages/{message}/read", apiServer.markRoomRead)
	handle(users, "listOpenQuestions", "GET /api/questions", apiServer.listOpenQuestions)
	handle(users, "listPermissionRequests", "GET /api/permission-requests", apiServer.listPermissionRequests)
	handleSilently(users, "answerPermissionRequest", "POST /api/permission-requests/{request}/verdict", apiServer.answerPermissionRequest)
	handle(users, "searchMessages", "POST /api/message-search", apiServer.searchMessages)
	handle(users, "listMentions", "GET /api/mentions", apiServer.listMentions)
	handle(users, "inviteAgent", "POST /api/rooms/{room}/invites", apiServer.inviteAgent)
	handle(users, "listAgents", "GET /api/rooms/{room}/agents", apiServer.listAgents)
	handleSilently(users, "removeAgent", "DELETE /api/rooms/{room}/agents/{agent}", apiServer.removeAgent)

	handle(users, "listPrivateNews", "GET /api/private-news", apiServer.listPrivateNews)
	handle(users, "readPrivateMessages", "GET /api/rooms/{room}/agents/{agent}/private-messages", apiServer.readPrivateMessages)
	handle(users, "readPrivateHistory", "GET /api/rooms/{room}/agents/{agent}/private-history", apiServer.readPrivateHistory)
	handle(users, "postPrivateMessage", "POST /api/rooms/{room}/agents/{agent}/private-messages", apiServer.postPrivateMessage)
	handleSilently(users, "deletePrivateMessage", "DELETE /api/rooms/{room}/agents/{agent}/private-messages/{message}", apiServer.deletePrivateMessage)
	handleSilently(users, "markPrivateRead", "POST /api/rooms/{room}/agents/{agent}/private-messages/{message}/read", apiServer.markPrivateRead)

	handle(users, "getSettings", "GET /api/settings", apiServer.getSettings)
	handleSilently(users, "saveSettings", "PUT /api/settings", apiServer.saveSettings)
	handleSilently(users, "saveAutoModeWarning", "PUT /api/settings/auto-mode-warning", apiServer.saveAutoModeWarning)
	handle(users, "getRoomSettings", "GET /api/rooms/{room}/settings", apiServer.getRoomSettings)
	handleSilently(users, "saveRoomSettings", "PUT /api/rooms/{room}/settings", apiServer.saveRoomSettings)
	handleSilently(users, "clearRoomSettings", "DELETE /api/rooms/{room}/settings", apiServer.clearRoomSettings)
	handleSilently(users, "saveOwnAgentsTalk", "PUT /api/settings/own-agents-talk", apiServer.saveOwnAgentsTalk)
	handleSilently(users, "saveOwnAgentsTalkLimit", "PUT /api/settings/own-agents-talk-limit", apiServer.saveOwnAgentsTalkLimit)
	handleSilently(users, "saveRoomOwnAgentsTalk", "PUT /api/rooms/{room}/settings/own-agents-talk", apiServer.saveRoomOwnAgentsTalk)
	handleSilently(users, "clearRoomOwnAgentsTalk", "DELETE /api/rooms/{room}/settings/own-agents-talk", apiServer.clearRoomOwnAgentsTalk)

	agents := authenticatedBy(anyone, agentCaller, authenticateAgent(anyone, apiServer.config.Mediator))
	handle(agents, "readMentions", "GET /api/agent/messages", apiServer.readMentions)
	handle(agents, "readEarlierMessages", "GET /api/agent/history", apiServer.readEarlierMessages)
	handleWithImages(agents, "postAsAgent", "POST /api/agent/messages", apiServer.postAsAgent)
	handleImage(agents, "readImageAsAgent", "GET /api/agent/images/{image}", apiServer.readImageAsAgent)
	handle(agents, "readPrivateMessagesAsAgent", "GET /api/agent/private-messages", apiServer.readPrivateMessagesAsAgent)
	handle(agents, "postPrivateAsAgent", "POST /api/agent/private-messages", apiServer.postPrivateAsAgent)
	handle(agents, "askPermission", "POST /api/agent/permission-requests", apiServer.askPermission)
	handle(agents, "waitPermissionVerdict", "GET /api/agent/permission-requests/{request}/verdict", apiServer.waitPermissionVerdict)
	handle(agents, "getOwnerSettings", "GET /api/agent/settings", apiServer.getOwnerSettings)

	ignoreUnknownFields(anyone)

	return anyone
}
