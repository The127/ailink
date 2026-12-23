package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheDocumentDescribesEveryRoute(t *testing.T) {
	t.Parallel()

	// act
	document, err := Document()

	// assert
	require.NoError(t, err)

	var described struct {
		Paths map[string]map[string]struct{ OperationID string }
	}

	require.NoError(t, json.Unmarshal(document, &described))

	for _, route := range (server{}).addRoutes(http.NewServeMux()) {
		method, path, _ := strings.Cut(route.pattern, " ")
		assert.Equal(t, route.id, described.Paths[path][strings.ToLower(method)].OperationID, route.pattern)
	}
}

// Unlike the lists in routes_test.go, this finds a new route by itself.
func TestOnlyTheConfigAndJoiningNeedNoAuthentication(t *testing.T) {
	t.Parallel()

	// arrange
	mux := http.NewServeMux()

	var open []string

	for _, route := range (server{}).addRoutes(mux) {
		method, path, _ := strings.Cut(route.pattern, " ")
		response := httptest.NewRecorder()

		if route.caller == "" {
			open = append(open, route.id)
			continue
		}

		// act
		mux.ServeHTTP(response, httptest.NewRequest(method, strings.NewReplacer("{", "", "}", "").Replace(path), nil))

		// assert
		assert.Equal(t, http.StatusUnauthorized, response.Code, route.pattern)
	}

	assert.Equal(t, []string{"getConfig", "joinRoom"}, open)
}
