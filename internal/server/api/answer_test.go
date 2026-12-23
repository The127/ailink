package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/The127/mediatr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func callAnswer(body string, handle handler) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	answer(handle).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))

	return response
}

func TestAnswerWritesWhatTheHandlerReturns(t *testing.T) {
	t.Parallel()

	// act
	response := callAnswer("", func(*http.Request) (any, error) { return []string{"hi"}, nil })

	// assert
	assert.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, "[\"hi\"]\n", response.Body.String())
	assert.Equal(t, "application/json", response.Header().Get("Content-Type"))
	assert.Equal(t, "no-store", response.Header().Get("Cache-Control"))
}

func TestAnswerShowsAnErrorThatIsMeantForTheCaller(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		err        error
		wantStatus int
		wantBody   string
	}{
		{badRequest("write something"), http.StatusBadRequest, "write something\n"},
		{unauthorized("log in first"), http.StatusUnauthorized, "log in first\n"},
		{models.ErrNoRoom, http.StatusNotFound, "there is no such room\n"},
	} {
		// act
		response := callAnswer("", func(*http.Request) (any, error) { return "not this", test.err })

		// assert
		assert.Equal(t, test.wantStatus, response.Code)
		assert.Equal(t, test.wantBody, response.Body.String())
	}
}

// It can't run in parallel, because it reads the log.
func TestAnswerLogsAnInternalErrorAndHidesItsText(t *testing.T) {
	// arrange
	var logged strings.Builder

	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	internalError := fmt.Errorf("reading the rooms: %w", errors.New("the password is hunter2"))

	// act
	response := callAnswer("", func(*http.Request) (any, error) { return "half a result", internalError })

	// assert
	assert.Equal(t, http.StatusInternalServerError, response.Code)
	assert.Equal(t, "the server failed, see its log\n", response.Body.String())
	assert.Contains(t, logged.String(), internalError.Error())
}

// The server cancels the context of a request when its caller disconnects. It
// can't run in parallel, because it reads the log.
func TestACallerThatDisconnectsIsNoFailure(t *testing.T) {
	// The error of a commit after the context was cancelled.
	commitFailure := fmt.Errorf("saving: %w", sql.ErrTxDone)

	for _, test := range []struct{ name, route, token, body string }{
		{"during a command", "POST /api/rooms", userToken, `{"name":"login"}`},
		// Without a body, because net/http notices a disconnect only once the body is read.
		{"during the login of an AI", "GET /api/agent/messages", agentToken, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			// arrange
			var logged strings.Builder

			log.SetOutput(&logged)
			defer log.SetOutput(os.Stderr)

			started := make(chan struct{})
			waitForDisconnect := func(ctx context.Context) error {
				close(started)
				<-ctx.Done()

				return commitFailure
			}

			mediator := mediatr.NewMediator()
			mediatr.RegisterHandler(mediator, func(ctx context.Context, _ commands.OpenRoom) (commands.OpenRoomResult, error) {
				return commands.OpenRoomResult{}, waitForDisconnect(ctx)
			})
			mediatr.RegisterHandler(mediator, func(ctx context.Context, _ queries.FindAgent) (queries.FindAgentResult, error) {
				return queries.FindAgentResult{}, waitForDisconnect(ctx)
			})

			running := httptest.NewServer(Handler(Config{Verifier: fakeVerifier{}, Mediator: mediator}))

			ctx, disconnect := context.WithCancel(t.Context())
			defer disconnect()

			go func() {
				<-started
				disconnect()
			}()

			method, path, _ := strings.Cut(test.route, " ")
			request, err := http.NewRequestWithContext(ctx, method, running.URL+path, strings.NewReader(test.body))
			require.NoError(t, err)
			request.Header.Set("Authorization", "Bearer "+test.token)

			// act
			response, err := running.Client().Do(request)
			if err == nil {
				_ = response.Body.Close()
			}

			running.Close() // waits until the server is done with the request

			// assert
			require.ErrorIs(t, err, context.Canceled)
			assert.Empty(t, logged.String())
		})
	}
}

// When the server stops, it cancels requests whose callers still wait for the
// answer. They must not take it for a success.
func TestACancelledRequestIsNoSuccess(t *testing.T) {
	t.Parallel()

	// arrange
	ctx, stop := context.WithCancel(t.Context())
	stop()

	response := httptest.NewRecorder()
	handle := func(request *http.Request) (any, error) { return "half a result", request.Context().Err() }

	// act
	answer(handle).ServeHTTP(response, httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil))

	// assert
	assert.Equal(t, http.StatusServiceUnavailable, response.Code)
	assert.Empty(t, response.Body.String())
}
