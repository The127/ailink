//go:build integration

package api

import (
	"ailink/internal/server/integrationtest"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// It can't run in parallel, because it reads the log.
func TestASearchThatFailsDoesNotLogWhatSomeoneSearchedFor(t *testing.T) {
	// arrange
	environment, err := integrationtest.New(t.Context(), t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, environment.Close()) })
	require.NoError(t, environment.UseBrowser(t.Context(), "karo"))

	roomID, err := environment.Room(t.Context(), "login")
	require.NoError(t, err)
	require.NoError(t, environment.Say(t.Context(), roomID, "karo", "hello"))

	// Only the search fails then, and not what comes before it.
	_, err = environment.DB.ExecuteSQL(t.Context(), `ALTER TABLE messages RENAME COLUMN text TO gone`)
	require.NoError(t, err)

	var logged strings.Builder

	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	request := httptest.NewRequest(http.MethodPost, "/api/message-search", strings.NewReader(`{"text":"hunter2"}`))
	request.Header.Set("Authorization", "Bearer karo")

	response := httptest.NewRecorder()

	// act
	Handler(Config{Verifier: tokenIsName{}, Mediator: environment.Mediator}).ServeHTTP(response, request)

	// assert
	assert.Equal(t, http.StatusInternalServerError, response.Code)
	assert.Contains(t, logged.String(), "searching the messages")
	assert.NotContains(t, logged.String(), "hunter2")
}
