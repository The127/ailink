package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAGroupRunsItsMiddlewaresInOrderAndLeavesItsParentAlone(t *testing.T) {
	t.Parallel()

	// arrange
	var ran []string

	note := func(name string) middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
				ran = append(ran, name)

				next.ServeHTTP(response, request)
			})
		}
	}
	mux := http.NewServeMux()
	parent := routeGroup{mux: mux, operations: new([]operation)}.with(note("first"))
	child := parent.with(note("second"))
	nothing := func(requestWith[noBody]) (struct{}, error) { return struct{}{}, nil }

	parent.handle("parent", "GET /parent", nothing)
	child.handle("child", "GET /child", nothing)

	// act
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/child", nil))
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/parent", nil))

	// assert
	assert.Equal(t, []string{"first", "second", "first"}, ran)
}
