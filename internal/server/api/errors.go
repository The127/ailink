package api

import (
	"ailink/internal/server/models"
	"ailink/internal/wire"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

// refusal is an error about the request itself. The caller gets to read its
// text, so it never holds the text of another error. The AIs' programs show the
// text to the AI as it is, so it is no JSON.
type refusal struct {
	status int
	text   string
	// reason tells a program why, where the status alone could mean something else.
	reason string
}

func (refused refusal) Error() string { return refused.text }

// GetStatus implements huma.StatusError.
func (refused refusal) GetStatus() int { return refused.status }

// GetHeaders implements huma.HeadersError.
func (refused refusal) GetHeaders() http.Header {
	if refused.reason == "" {
		return nil
	}

	return http.Header{wire.RefusalHeader: {refused.reason}}
}

// ContentType implements huma.ContentTypeFilter.
func (refusal) ContentType(string) string { return "text/plain; charset=utf-8" }

// Schema implements huma.SchemaProvider.
func (refusal) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Description: "Why the request was refused, in one line"}
}

// refusalFormat writes a refusal as one line of text.
var refusalFormat = huma.Format{
	Marshal: func(writer io.Writer, value any) error {
		refused, isRefusal := value.(refusal)
		if !isRefusal {
			return errors.New("only a refusal is plain text")
		}

		if refused.text == "" {
			return nil
		}

		_, err := io.WriteString(writer, refused.text+"\n")

		return err
	},
}

var errServerFailed = refusal{status: http.StatusInternalServerError, text: "the server failed, see its log"}

// badRequest refuses a request that has a mistake in it.
func badRequest(text string) error {
	return refusal{status: http.StatusBadRequest, text: text}
}

// unauthorized refuses a caller who has not proven who they are.
func unauthorized(text string) error {
	return refusal{status: http.StatusUnauthorized, text: text}
}

// toRefusal shows the caller only errors that are meant for them. All others go
// to the log, unless the request was cancelled.
func toRefusal(ctx context.Context, err error) refusal {
	var refused refusal

	switch {
	case errors.As(err, &refused):
		return refused
	case errors.Is(err, models.ErrNoRoom), errors.Is(err, models.ErrNoMessage), errors.Is(err, models.ErrNoAgent), errors.Is(err, models.ErrNoQuestion):
		return refusal{status: http.StatusNotFound, text: err.Error()}
	case errors.Is(err, models.ErrOwnerAway):
		// The programs of AIs stop asking after a 401, also the old ones, which don't
		// know the header. After any other status they ask again every 2 seconds.
		return refusal{status: http.StatusUnauthorized, text: err.Error(), reason: wire.OwnerAway}
	case errors.Is(err, models.ErrApproved):
		return refusal{status: http.StatusConflict, text: err.Error()}
	case errors.Is(err, models.ErrBadCode), errors.Is(err, models.ErrNotYourMessage), errors.Is(err, models.ErrNothingWritten):
		return refusal{status: http.StatusForbidden, text: err.Error()}
	case errors.Is(err, models.ErrNotErased):
		log.Print(err)
		return refusal{status: http.StatusInternalServerError, text: models.ErrNotErased.Error()}
	case ctx.Err() != nil:
		// The caller left, or the server is stopping. The error can be any that the
		// cancelled work ran into, so only the context tells. A caller that is still
		// there must not take the answer for a success.
		return refusal{status: http.StatusServiceUnavailable}
	default:
		log.Print(err)
		return errServerFailed
	}
}

// writeRefusal ends a request in a middleware.
func writeRefusal(api huma.API, ctx huma.Context, err error) {
	refused := toRefusal(ctx.Context(), err)

	// Huma sets them only on errors that a handler returns.
	for name, values := range refused.GetHeaders() {
		ctx.SetHeader(name, values[0])
	}

	// It only fails if the caller went away, so there is nobody to tell.
	_ = huma.WriteErr(api, ctx, refused.status, refused.text, refused)
}

func newRefusal(status int, text string, _ ...error) huma.StatusError {
	return refusal{status: status, text: text}
}

// refuseRequest puts what huma found wrong with a request into our words. The
// first mistake is enough.
func refuseRequest(ctx huma.Context, status int, text string, mistakes ...error) huma.StatusError {
	var (
		first   error
		refused refusal
		detail  *huma.ErrorDetail
	)

	if len(mistakes) > 0 {
		first = mistakes[0]
	}

	switch {
	case errors.As(first, &refused):
		return refused
	case ctx.Context().Err() != nil:
		return refusal{status: http.StatusServiceUnavailable}
	case status >= http.StatusInternalServerError:
		log.Print(text, ": ", first)
		return errServerFailed
	case status == http.StatusRequestTimeout:
		return refusal{status: status, text: "send the request faster"}
	}

	if errors.As(first, &detail) {
		if name, inPath := strings.CutPrefix(detail.Location, "path."); inPath {
			return refusal{status: http.StatusBadRequest, text: "the " + name + " in the path is not an ID"}
		}

		if name, inQuery := strings.CutPrefix(detail.Location, "query."); inQuery {
			return refusal{status: http.StatusBadRequest, text: "the " + name + " parameter is not an ID"}
		}
	}

	return refusal{status: http.StatusBadRequest, text: "send JSON of up to 64 KiB"}
}
