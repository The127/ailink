package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"context"
	"database/sql"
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
			mediatr.RegisterHandler(mediator, recordNothing)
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

	mediator := mediatorAnswering[queries.ListRooms](queries.ListRoomsResult{}, context.Canceled)
	request := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/rooms", nil)
	request.Header.Set("Authorization", "Bearer "+userToken)

	response := httptest.NewRecorder()

	// act
	Handler(Config{Verifier: fakeVerifier{}, Mediator: mediator}).ServeHTTP(response, request)

	// assert
	assert.Equal(t, http.StatusServiceUnavailable, response.Code)
	assert.Empty(t, response.Body.String())
}

// Programs of version 0.3.0 send no Content-Type, and other callers may send any.
func TestTheHeadersDontChangeTheFormat(t *testing.T) {
	t.Parallel()

	for _, format := range []string{"", "text/plain", "application/x-www-form-urlencoded", "application/cbor"} {
		// arrange
		mediator := mediatorAnswering[commands.OpenRoom](commands.OpenRoomResult{}, nil)
		request := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"name":"login fails"}`))
		request.Header.Set("Authorization", "Bearer "+userToken)
		request.Header.Set("Content-Type", format)
		request.Header.Set("Accept", format)

		response := httptest.NewRecorder()

		// act
		Handler(Config{Verifier: fakeVerifier{}, Mediator: mediator}).ServeHTTP(response, request)

		// assert
		assert.Equal(t, http.StatusOK, response.Code, format)
		assert.Equal(t, "application/json", response.Header().Get("Content-Type"), format)
	}
}

func TestAPathOfTheAPIThatIsNoRouteIsNotTheApp(t *testing.T) {
	t.Parallel()

	for route, want := range map[string]int{
		"GET /api":              http.StatusNotFound,
		"GET /api/":             http.StatusNotFound,
		"GET /api/nothing":      http.StatusNotFound,
		"GET /api/openapi.json": http.StatusNotFound,
		"PATCH /api/rooms":      http.StatusNotFound,
		"HEAD /api/config":      http.StatusOK,
	} {
		// act
		response := send(mediatr.NewMediator(), route, "", ``)

		// assert
		assert.Equal(t, want, response.Code, route)
	}
}
