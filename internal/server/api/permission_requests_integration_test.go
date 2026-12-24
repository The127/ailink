//go:build integration

package api

import (
	"net/http"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/danielgtaylor/huma/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const askedText = "nobody-else-may-see-this-command"

// The time in the bubble is only for the requests that wait for news. They end
// after 25 seconds of it, at once.
func TestNobodyElseSeesASignOfAPermissionRequestOnAnyRoute(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		// arrange
		fixture := newPrivateChatFixture(t)

		readAll := func() map[string]string {
			answers := map[string]string{}

			for _, caller := range fixture.outsiders {
				for _, route := range routesOf(caller.caller) {
					if route.Method == http.MethodGet {
						response := fixture.send(t, caller, route, fixture.agent.ID, unknownID, "")
						answers[caller.name+" "+route.OperationID] = response.Result().Status + response.Body.String()
					}
				}
			}

			return answers
		}

		// The first round counts the AIs that ask as connected.
		readAll()

		before := readAll()

		// act
		requestID, err := fixture.environment.AskPermission(t.Context(), fixture.agent, askedText, true)
		require.NoError(t, err)

		after := readAll()

		// assert
		assert.Equal(t, before, after)

		for _, caller := range fixture.outsiders {
			for _, route := range routesOf(caller.caller) {
				if !strings.Contains(route.Path, "{request}") {
					continue
				}

				name := caller.name + " " + route.OperationID

				// act
				known := fixture.send(t, caller, route, fixture.agent.ID, requestID, "")
				unknown := fixture.send(t, caller, route, fixture.agent.ID, unknownID, "")

				// assert
				assert.Equal(t, http.StatusNotFound, known.Code, name)
				assert.Equal(t, unknown.Body.String(), known.Body.String(), name)
			}
		}

		owned, err := fixture.environment.PermissionRequests(t.Context(), "karo")
		require.NoError(t, err)
		require.Len(t, owned, 1, "nobody else answered it")

		// act
		answer := &huma.Operation{Method: http.MethodPost, Path: "/api/permission-requests/{request}/verdict"}
		answered := fixture.send(t, outsider{token: "karo"}, answer, fixture.agent.ID, requestID, "")

		// assert
		assert.Equal(t, http.StatusNoContent, answered.Code)
	})
}
