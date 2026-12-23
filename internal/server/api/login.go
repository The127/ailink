package api

import (
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"errors"
	"net/http"
	"strings"

	"github.com/The127/mediatr"
)

// userHandler is a request by someone who is logged in.
type userHandler func(w http.ResponseWriter, r *http.Request, username string)

// agentHandler is a request by an AI session in a room.
type agentHandler func(w http.ResponseWriter, r *http.Request, agent models.Agent)

func (s server) asUser(next userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, found := bearerToken(r)
		if !found {
			http.Error(w, "log in first", http.StatusUnauthorized)
			return
		}

		username, err := s.config.Verifier.Username(r.Context(), token)
		if err != nil {
			http.Error(w, "log in first", http.StatusUnauthorized)
			return
		}

		next(w, r, username)
	}
}

func (s server) asAgent(next agentHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, found := bearerToken(r)
		if !found {
			http.Error(w, "join with an invite code first", http.StatusUnauthorized)
			return
		}

		result, err := mediatr.Send[queries.FindAgentResult](r.Context(), s.mediator, queries.FindAgent{Token: token})
		if errors.Is(err, models.ErrNoAgent) {
			http.Error(w, "join with an invite code first", http.StatusUnauthorized)
			return
		}

		if err != nil {
			writeError(w, err)
			return
		}

		next(w, r, result.Agent)
	}
}

func bearerToken(r *http.Request) (string, bool) {
	token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return token, found && token != ""
}

func (s server) getConfig(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]string{"issuer": s.config.Issuer, "clientId": s.config.ClientID, "scopes": s.config.Scopes})
}

func (s server) getMe(w http.ResponseWriter, _ *http.Request, username string) {
	writeJSON(w, map[string]string{"username": username})
}
