package api

import (
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/The127/mediatr"
)

type (
	usernameKey struct{}
	agentKey    struct{}
)

// A route in the wrong group is our mistake and not the caller's, so these are
// logged and answered as internal errors.
var (
	errNoUser  = errors.New("the route needs a user, but authenticateUser did not run")
	errNoAgent = errors.New("the route needs an AI, but authenticateAgent did not run")
)

// authenticateUser lets only people through who send a valid JWT access token.
func authenticateUser(verifier Verifier) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			token, found := bearerToken(request)
			if !found {
				writeError(response, request, unauthorized("log in first"))
				return
			}

			username, err := verifier.Username(request.Context(), token)
			if err != nil {
				writeError(response, request, unauthorized("log in first"))
				return
			}

			next.ServeHTTP(response, request.WithContext(context.WithValue(request.Context(), usernameKey{}, username)))
		})
	}
}

// usernameFrom is the user that authenticateUser let through.
func usernameFrom(ctx context.Context) (string, error) {
	username, found := ctx.Value(usernameKey{}).(string)
	if !found {
		return "", errNoUser
	}

	return username, nil
}

// authenticateAgent lets only AIs through that send the token they got for
// their invite code.
func authenticateAgent(mediator mediatr.Mediator) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			token, found := bearerToken(request)
			if !found {
				writeError(response, request, unauthorized("join with an invite code first"))
				return
			}

			result, err := mediatr.Send[queries.FindAgentResult](request.Context(), mediator, queries.FindAgent{Token: token})
			if errors.Is(err, models.ErrNoAgent) {
				writeError(response, request, unauthorized("join with an invite code first"))
				return
			}

			if err != nil {
				writeError(response, request, err)
				return
			}

			next.ServeHTTP(response, request.WithContext(context.WithValue(request.Context(), agentKey{}, result.Agent)))
		})
	}
}

// agentFrom is the AI that authenticateAgent let through.
func agentFrom(ctx context.Context) (models.Agent, error) {
	agent, found := ctx.Value(agentKey{}).(models.Agent)
	if !found {
		return models.Agent{}, errNoAgent
	}

	return agent, nil
}

func bearerToken(request *http.Request) (string, bool) {
	token, found := strings.CutPrefix(request.Header.Get("Authorization"), "Bearer ")
	return token, found && token != ""
}
