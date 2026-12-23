package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
)

// A handler in the wrong group must fail and never go on without a caller. It
// can't run in parallel, because it reads the log.
func TestAHandlerWithoutItsAuthenticationFails(t *testing.T) {
	for _, test := range []struct {
		add  func(api huma.API)
		want error
	}{
		{func(api huma.API) { handleSilently(api, "misplaced", "GET /", neverRun[AsUser]) }, errNoUser},
		{func(api huma.API) { handleSilently(api, "misplaced", "GET /", neverRun[AsAgent]) }, errNoAgent},
		{func(api huma.API) { handleSilently(api, "misplaced", "GET /", neverRun[listMentionsInput]) }, errNoUser},
		{func(api huma.API) { handleSilently(api, "misplaced", "GET /", neverRun[readMentionsInput]) }, errNoAgent},
	} {
		// arrange
		var logged strings.Builder

		log.SetOutput(&logged)
		defer log.SetOutput(os.Stderr)

		router := chi.NewRouter()
		test.add(newAPI(router))

		response := httptest.NewRecorder()

		// act
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

		// assert
		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Contains(t, logged.String(), test.want.Error())
	}
}

func neverRun[Input any](context.Context, *Input) error { return errors.New("the handler ran") }
