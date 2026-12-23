package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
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
			refuse(api, ctx, huma.Error401Unauthorized("log in first"))
			return
		}

		username, err := verifier.Username(ctx.Context(), token)
		if err != nil {
			refuse(api, ctx, huma.Error401Unauthorized("log in first"))
			return
		}

		_, err = mediatr.Send[commands.RecordOwnerUseResult](ctx.Context(), mediator, commands.RecordOwnerUse{Owner: username})
		if err != nil {
			refuse(api, ctx, err)
			return
		}

		next(huma.WithValue(ctx, usernameKey{}, username))
	}
}

// authenticateAgent lets only AIs through that send the token they got for
// their invite code.
func authenticateAgent(api huma.API, mediator mediatr.Mediator) humaMiddleware {
	return func(ctx huma.Context, next func(huma.Context)) {
		token, found := bearerToken(ctx)
		if !found {
			refuse(api, ctx, huma.Error401Unauthorized("join with an invite code first"))
			return
		}

		result, err := mediatr.Send[queries.FindAgentResult](ctx.Context(), mediator, queries.FindAgent{Token: token})
		if errors.Is(err, models.ErrNoAgent) {
			refuse(api, ctx, huma.Error401Unauthorized("join with an invite code first"))
			return
		}

		if err != nil {
			refuse(api, ctx, err)
			return
		}

		next(huma.WithValue(ctx, agentKey{}, result.Agent))
	}
}

func bearerToken(ctx huma.Context) (string, bool) {
	token, found := strings.CutPrefix(ctx.Header("Authorization"), "Bearer ")
	return token, found && token != ""
}
