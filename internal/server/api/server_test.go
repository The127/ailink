package api

import (
	"ailink/internal/server/queries"
	"context"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/The127/mediatr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeVerifier struct{}

func (fakeVerifier) Username(_ context.Context, token string) (string, error) {
	if token != "good" {
		return "", errors.New("no")
	}

	return "karo", nil
}

func TestEveryAppPathServesTheAppWithItsPolicy(t *testing.T) {
	t.Parallel()

	// arrange
	ui := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(ui, "index.html"), []byte("the app"), 0o600))
	handler := Handler(Config{UI: os.DirFS(ui), Issuer: "https://auth.example.com/oidc/x"})
	response := httptest.NewRecorder()

	// act
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/rooms/1", nil))

	// assert
	assert.Equal(t, "the app", response.Body.String())
	policy := response.Header().Get("Content-Security-Policy")
	assert.Contains(t, policy, "connect-src 'self' https://auth.example.com;")
	assert.Contains(t, policy, "img-src 'self' blob:;")
	assert.Equal(t, 1, strings.Count(policy, "blob:"), "only images may come from the page's memory")
	assert.Contains(t, policy, "frame-ancestors 'none'")
}

func TestOnlyFilesNamedByTheirContentAreKeptByTheBrowser(t *testing.T) {
	t.Parallel()

	// arrange
	app := fstest.MapFS{
		"index.html":           {Data: []byte("the app")},
		"assets/app-1a2b3c.js": {Data: []byte("code")},
	}
	handler := Handler(Config{UI: app, Issuer: "https://auth.example.com/oidc/x"})

	for path, want := range map[string]string{
		"/assets/app-1a2b3c.js": "public, max-age=31536000, immutable",
		"/assets/gone.js":       "",
		"/rooms/1":              "",
	} {
		response := httptest.NewRecorder()

		// act
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))

		// assert
		assert.Equal(t, want, response.Header().Get("Cache-Control"), path)
	}
}

func TestARefusedTokenNeverReachesAHandler(t *testing.T) {
	t.Parallel()

	// arrange: a mediator without handlers fails on anything that gets through
	handler := Handler(Config{Verifier: fakeVerifier{}, Mediator: mediatr.NewMediator()})
	request := httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"name":"x"}`))
	request.Header.Set("Authorization", "Bearer bad")

	response := httptest.NewRecorder()

	// act
	handler.ServeHTTP(response, request)

	// assert
	assert.Equal(t, http.StatusUnauthorized, response.Code)
}

// The browser drops its waiting request when it leaves a room. It can't run in
// parallel, because it reads the log.
func TestAReaderThatLeavesIsNoFailure(t *testing.T) {
	// arrange
	mediator := mediatr.NewMediator()
	mediatr.RegisterHandler(mediator, recordNothing)
	mediatr.RegisterHandler(mediator, func(ctx context.Context, _ queries.WaitMessages) (queries.WaitMessagesResult, error) {
		<-ctx.Done()
		return queries.WaitMessagesResult{}, ctx.Err()
	})
	handler := Handler(Config{Verifier: fakeVerifier{}, Mediator: mediator})

	var logged strings.Builder

	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	ctx, leave := context.WithCancel(t.Context())
	time.AfterFunc(20*time.Millisecond, leave)

	request := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/rooms/01a3f2c0-0000-7000-8000-000000000001/messages", nil)
	request.Header.Set("Authorization", "Bearer good")

	response := httptest.NewRecorder()

	// act
	handler.ServeHTTP(response, request)

	// assert
	assert.Empty(t, logged.String())
	assert.Equal(t, http.StatusServiceUnavailable, response.Code)
}
