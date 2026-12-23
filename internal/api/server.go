// Package api is the HTTP API and the browser app. Its handlers only decode the
// request, send it through the mediator and encode the answer.
package api

import (
	"ailink/internal/auth"
	"ailink/internal/models"
	"context"
	"net/http"

	"github.com/The127/go-random"
	"github.com/The127/mediatr"
)

// Provider is where people log in.
type Provider interface {
	LoginURL(attempt auth.Attempt) string
	Exchange(ctx context.Context, code string, attempt auth.Attempt) (models.Login, error)
	LogoutURL(idToken string) string
}

// Config is what the server needs.
type Config struct {
	Mediator mediatr.Mediator
	Provider Provider
	Random   random.Service
	// PublicURL is where browsers reach ailink.
	PublicURL string
	// UI is the folder with the built browser app.
	UI string
}

// Handler serves the API under /api and the browser app everywhere else.
func Handler(config Config) http.Handler {
	s := server{config: config, mediator: config.Mediator}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /auth/login", s.startLogin)
	mux.HandleFunc("GET "+auth.CallbackPath, s.finishLogin)
	mux.HandleFunc("POST /auth/logout", s.logout)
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

	// Cookies go along with requests other sites make, so refuse those.
	return securityHeaders(http.NewCrossOriginProtection().Handler(mux))
}

type server struct {
	config   Config
	mediator mediatr.Mediator
}
