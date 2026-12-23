package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"errors"
	"strings"

	"github.com/The127/mediatr"
	"github.com/danielgtaylor/huma/v2"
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

// authenticateUser lets only people through who send a valid JWT access token. It
// records that they use ailink, which keeps their AIs' access. If that fails, the
// request does too, so that nobody invites an AI without a stored use.
func authenticateUser(api huma.API, verifier Verifier, mediator mediatr.Mediator) humaMiddleware {
	return func(ctx huma.Context, next func(huma.Context)) {
		token, found := bearerToken(ctx)
		if !found {
			writeRefusal(api, ctx, unauthorized("log in first"))
			return
		}

		username, err := verifier.Username(ctx.Context(), token)
		if err != nil {
			writeRefusal(api, ctx, unauthorized("log in first"))
			return
		}

		_, err = mediatr.Send[commands.RecordOwnerUseResult](ctx.Context(), mediator, commands.RecordOwnerUse{Owner: username})
		if err != nil {
			writeRefusal(api, ctx, err)
			return
		}

		next(huma.WithValue(ctx, usernameKey{}, username))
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
func authenticateAgent(api huma.API, mediator mediatr.Mediator) humaMiddleware {
	return func(ctx huma.Context, next func(huma.Context)) {
		token, found := bearerToken(ctx)
		if !found {
			writeRefusal(api, ctx, unauthorized("join with an invite code first"))
			return
		}

		result, err := mediatr.Send[queries.FindAgentResult](ctx.Context(), mediator, queries.FindAgent{Token: token})
		if errors.Is(err, models.ErrNoAgent) {
			writeRefusal(api, ctx, unauthorized("join with an invite code first"))
			return
		}

		if err != nil {
			writeRefusal(api, ctx, err)
			return
		}

		next(huma.WithValue(ctx, agentKey{}, result.Agent))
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

func bearerToken(ctx huma.Context) (string, bool) {
	token, found := strings.CutPrefix(ctx.Header("Authorization"), "Bearer ")
	return token, found && token != ""
}
