package api

import (
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// A handler in the wrong group must fail and never go on without a caller. It
// can't run in parallel, because it reads the log.
func TestAHandlerWithoutItsAuthenticationFails(t *testing.T) {
	for _, test := range []struct {
		handle handler
		want   error
	}{
		{func(request *http.Request) (any, error) { return usernameFrom(request.Context()) }, errNoUser},
		{func(request *http.Request) (any, error) { return agentFrom(request.Context()) }, errNoAgent},
	} {
		// arrange
		var logged strings.Builder

		log.SetOutput(&logged)
		defer log.SetOutput(os.Stderr)

		mux := http.NewServeMux()
		routeGroup{mux: mux}.handle("GET /", test.handle)

		response := httptest.NewRecorder()

		// act
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

		// assert
		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, "the server failed, see its log\n", response.Body.String())
		assert.Contains(t, logged.String(), test.want.Error())
	}
}
