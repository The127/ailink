package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
)

// Unlike the lists in routes_test.go, this finds a new route by itself.
func TestOnlyTheConfigAndJoiningNeedNoAuthentication(t *testing.T) {
	t.Parallel()

	// arrange
	router := chi.NewRouter()

	var open []string

	for path, described := range (server{}).addRoutes(router).OpenAPI().Paths {
		for _, operation := range []*huma.Operation{described.Get, described.Put, described.Post, described.Delete} {
			if operation == nil {
				continue
			}

			if len(operation.Security) == 0 {
				open = append(open, operation.OperationID)
				continue
			}

			response := httptest.NewRecorder()

			// act
			router.ServeHTTP(response, httptest.NewRequest(operation.Method, strings.NewReplacer("{", "", "}", "").Replace(path), nil))

			// assert
			assert.Equal(t, http.StatusUnauthorized, response.Code, operation.OperationID)
		}
	}

	assert.ElementsMatch(t, []string{"getConfig", "joinRoom"}, open)
}
