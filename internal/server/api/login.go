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
type userHandler func(response http.ResponseWriter, request *http.Request, username string)

// agentHandler is a request by an AI session in a room.
type agentHandler func(response http.ResponseWriter, request *http.Request, agent models.Agent)

func (apiServer server) asUser(next userHandler) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		token, found := bearerToken(request)
		if !found {
			http.Error(response, "log in first", http.StatusUnauthorized)
			return
		}

		username, err := apiServer.config.Verifier.Username(request.Context(), token)
		if err != nil {
			http.Error(response, "log in first", http.StatusUnauthorized)
			return
		}

		next(response, request, username)
	}
}

func (apiServer server) asAgent(next agentHandler) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		token, found := bearerToken(request)
		if !found {
			http.Error(response, "join with an invite code first", http.StatusUnauthorized)
			return
		}

		result, err := mediatr.Send[queries.FindAgentResult](request.Context(), apiServer.mediator, queries.FindAgent{Token: token})
		if errors.Is(err, models.ErrNoAgent) {
			http.Error(response, "join with an invite code first", http.StatusUnauthorized)
			return
		}

		if err != nil {
			writeError(response, err)
			return
		}

		next(response, request, result.Agent)
	}
}

func bearerToken(request *http.Request) (string, bool) {
	token, found := strings.CutPrefix(request.Header.Get("Authorization"), "Bearer ")
	return token, found && token != ""
}

func (apiServer server) getConfig(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, map[string]string{"issuer": apiServer.config.Issuer, "clientId": apiServer.config.ClientID, "scopes": apiServer.config.Scopes})
}

func (apiServer server) getMe(response http.ResponseWriter, _ *http.Request, username string) {
	writeJSON(response, map[string]string{"username": username})
}
