package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/The127/mediatr"
)

// longPollTime is how long a request for news stays open before it returns empty.
const longPollTime = 25 * time.Second

// longPoll sends a query that waits for news. If there is none in time, the
// result is empty.
func longPoll[Result any](request *http.Request, mediator mediatr.Mediator, query any) (Result, error) {
	ctx, cancel := context.WithTimeout(request.Context(), longPollTime)
	defer cancel()

	result, err := mediatr.Send[Result](ctx, mediator, query)
	// A reader that went away is not a failure.
	if request.Context().Err() != nil {
		return result, errReaderLeft
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return result, nil
	}

	return result, err
}
