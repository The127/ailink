package api

import (
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
)

// A handler in the wrong group must fail and never go on without a caller. It
// can't run in parallel, because it reads the log.
func TestAHandlerWithoutItsAuthenticationFails(t *testing.T) {
	for _, test := range []struct {
		handle func(ctx context.Context) error
		want   error
	}{
		{func(ctx context.Context) error { _, err := usernameFrom(ctx); return err }, errNoUser},
		{func(ctx context.Context) error { _, err := agentFrom(ctx); return err }, errNoAgent},
	} {
		// arrange
		var logged strings.Builder

		log.SetOutput(&logged)
		defer log.SetOutput(os.Stderr)

		router := chi.NewRouter()
		handle(newAPI(router), "misplaced", "GET /", func(ctx context.Context, _ *noInput) (struct{}, error) {
			return struct{}{}, test.handle(ctx)
		})

		response := httptest.NewRecorder()

		// act
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

		// assert
		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "the server failed, see its log\n", response.Body.String())
		assert.Contains(t, logged.String(), test.want.Error())
	}
}
