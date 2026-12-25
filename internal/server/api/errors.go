package api

import (
	"ailink/internal/server/models"
	"ailink/internal/wire"
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// toStatusError shows the caller only errors that are meant for them. All others
// go to the log, unless the request was cancelled.
func toStatusError(ctx context.Context, err error) error {
	var known huma.StatusError

	switch {
	case errors.As(err, &known):
		return known
	case errors.Is(err, models.ErrNoRoom), errors.Is(err, models.ErrNoMember), errors.Is(err, models.ErrNoMessage), errors.Is(err, models.ErrNoAgent), errors.Is(err, models.ErrNoQuestion),
		errors.Is(err, models.ErrNoChoices), errors.Is(err, models.ErrNoImage), errors.Is(err, models.ErrNoPermissionRequest):
		return huma.Error404NotFound(err.Error())
	case errors.Is(err, models.ErrOwnerAway):
		// The programs of AIs stop asking after a 401, also the old ones, which don't
		// know the header. After any other status they ask again every 2 seconds.
		return huma.ErrorWithHeaders(huma.Error401Unauthorized(err.Error()), http.Header{wire.RefusalHeader: {wire.OwnerAway}})
	case errors.Is(err, models.ErrApproved), errors.Is(err, models.ErrAnswered), errors.Is(err, models.ErrNoImageSpace),
		errors.Is(err, models.ErrRenamedMeanwhile):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, models.ErrBadCode), errors.Is(err, models.ErrNotYourMessage), errors.Is(err, models.ErrNothingWritten),
		errors.Is(err, models.ErrNotYourAI), errors.Is(err, models.ErrNotYourRoom), errors.Is(err, models.ErrManagerStays),
		errors.Is(err, models.ErrManagerNotAway):
		return huma.Error403Forbidden(err.Error())
	case errors.Is(err, models.ErrBadChoices), errors.Is(err, models.ErrNotOffered), errors.Is(err, models.ErrBadImage), errors.Is(err, models.ErrNotAllShown),
		errors.Is(err, models.ErrBadOwnAgentsTalkLimit), errors.Is(err, models.ErrNoSettingToChange):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, models.ErrNotErased):
		log.Print(err)
		return huma.Error500InternalServerError(models.ErrNotErased.Error())
	case errors.Is(err, models.ErrPrivateNotErased):
		log.Print(err)
		return huma.Error500InternalServerError(models.ErrPrivateNotErased.Error())
	case errors.Is(err, models.ErrChatNotErased):
		log.Print(err)
		return huma.Error500InternalServerError(models.ErrChatNotErased.Error())
	case errors.Is(err, models.ErrMemberChatsNotErased):
		log.Print(err)
		return huma.Error500InternalServerError(models.ErrMemberChatsNotErased.Error())
	case ctx.Err() != nil:
		// The caller left, or the server is stopping. The error can be any that the
		// cancelled work ran into, so only the context tells. A caller that is still
		// there must not take the answer for a success.
		return huma.Error503ServiceUnavailable("the request was cancelled")
	default:
		log.Print(err)
		return huma.Error500InternalServerError("the server failed, see its log")
	}
}

// refuse ends a request in a middleware.
func refuse(api huma.API, ctx huma.Context, err error) {
	refused := toStatusError(ctx.Context(), err)

	// Huma sets them only on errors that a handler returns.
	var withHeaders huma.HeadersError
	if errors.As(refused, &withHeaders) {
		for name, values := range withHeaders.GetHeaders() {
			ctx.SetHeader(name, values[0])
		}
	}

	status := http.StatusInternalServerError

	var known huma.StatusError
	if errors.As(refused, &known) {
		status = known.GetStatus()
	}

	// It only fails if the caller went away, so there is nobody to tell.
	_ = huma.WriteErr(api, ctx, status, refused.Error())
}
