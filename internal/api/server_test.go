package api

import (
	"ailink/internal/commands"
	"ailink/internal/models"
	"ailink/internal/queries"
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/The127/mediatr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// useSession answers who is logged in: the cookie "good" is karo.
func useSession(_ context.Context, command commands.UseSession) (commands.UseSessionResult, error) {
	if command.Token != "good" {
		return commands.UseSessionResult{}, models.ErrNoSession
	}

	return commands.UseSessionResult{Username: "karo"}, nil
}

func withSession(request *http.Request, token string) *http.Request {
	// A request carries only the name and the value of a cookie.
	request.AddCookie(&http.Cookie{Name: "ailink_session", Value: token}) //nolint:gosec
	return request
}

func TestEveryAppPathServesTheAppWithItsPolicy(t *testing.T) {
	t.Parallel()

	// arrange
	ui := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(ui, "index.html"), []byte("the app"), 0o600))
	handler := Handler(Config{UI: ui})
	response := httptest.NewRecorder()

	// act
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/rooms/1", nil))

	// assert
	assert.Equal(t, "the app", response.Body.String())
	policy := response.Header().Get("Content-Security-Policy")
	assert.Contains(t, policy, "default-src 'self';")
	assert.Contains(t, policy, "frame-ancestors 'none'")
}

func TestARefusedSessionNeverReachesAHandler(t *testing.T) {
	t.Parallel()

	// arrange: a mediator without other handlers fails on anything that gets through
	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, useSession)
	handler := Handler(Config{Mediator: mediator})
	request := withSession(httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"name":"x"}`)), "bad")
	response := httptest.NewRecorder()

	// act
	handler.ServeHTTP(response, request)

	// assert
	assert.Equal(t, http.StatusUnauthorized, response.Code)
}

func TestAnotherSiteCantUseTheSession(t *testing.T) {
	t.Parallel()

	// arrange
	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, useSession)
	handler := Handler(Config{Mediator: mediator})
	request := withSession(httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"name":"x"}`)), "good")
	request.Header.Set("Sec-Fetch-Site", "cross-site")

	response := httptest.NewRecorder()

	// act
	handler.ServeHTTP(response, request)

	// assert
	assert.Equal(t, http.StatusForbidden, response.Code)
}

func TestALoginReturnsOnlyToAilink(t *testing.T) {
	t.Parallel()

	for given, want := range map[string]string{
		"/rooms/1": "/rooms/1", "": "/", "https://evil.example.com": "/",
		"//evil.example.com": "/", "/\\evil.example.com": "/", "/\t/evil.example.com": "/",
	} {
		// act
		path := ownPath(given)

		// assert
		assert.Equal(t, want, path, "from %q", given)
	}
}

// The browser drops its waiting request when it leaves a room. It can't run in
// parallel, because it reads the log.
func TestAReaderThatLeavesIsNoFailure(t *testing.T) {
	// arrange
	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, useSession)
	mediatr.RegisterHandler(mediator, func(ctx context.Context, _ queries.WaitMessages) (queries.WaitMessagesResult, error) {
		<-ctx.Done()
		return queries.WaitMessagesResult{}, ctx.Err()
	})
	handler := Handler(Config{Mediator: mediator})

	var logged strings.Builder

	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	ctx, leave := context.WithCancel(t.Context())
	time.AfterFunc(20*time.Millisecond, leave)

	request := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/rooms/01a3f2c0-0000-7000-8000-000000000001/messages", nil)
	withSession(request, "good")

	response := httptest.NewRecorder()

	// act
	handler.ServeHTTP(response, request)

	// assert
	assert.Empty(t, logged.String())
	assert.Empty(t, response.Body.String())
}
