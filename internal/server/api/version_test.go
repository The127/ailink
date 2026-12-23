package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/wire"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/stretchr/testify/assert"
)

func joinWithVersion(oldestProgram *semver.Version, sent string) *httptest.ResponseRecorder {
	handler := Handler(Config{
		Mediator:      mediatorAnswering[commands.JoinRoom](commands.JoinRoomResult{}, nil),
		OldestProgram: oldestProgram,
	})
	request := httptest.NewRequest(http.MethodPost, "/api/join", strings.NewReader(`{"code":"ABCD-EFGH"}`))

	if sent != "" {
		request.Header.Set(wire.VersionHeader, sent)
	}

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	return response
}

func TestAProgramThatIsTooOldIsToldToUpdate(t *testing.T) {
	t.Parallel()

	for _, sent := range []string{
		"0.9.9", "0.10.0-rc.1", "", "latest", "v0.10.0", "1", "0.10", "99999999999999999999.0.0", "1.0.0, 0.1.0",
	} {
		// act
		response := joinWithVersion(semver.MustParse("0.10.0"), sent)

		// assert
		assert.Equal(t, http.StatusUpgradeRequired, response.Code, sent)
		assert.Equal(t, "this ailink plugin is too old for the server, so update the plugin and restart the session\n", response.Body.String(), sent)
	}
}

func TestAProgramThatIsNewEnoughJoins(t *testing.T) {
	t.Parallel()

	for _, sent := range []string{"0.10.0", "0.10.1", "1.0.0"} {
		// act
		response := joinWithVersion(semver.MustParse("0.10.0"), sent)

		// assert
		assert.Equal(t, http.StatusOK, response.Code, sent)
	}
}

func TestEveryProgramJoinsWithoutAnOldestVersion(t *testing.T) {
	t.Parallel()

	for _, sent := range []string{"", "0.0.0-dev", "0.3.0", "latest"} {
		// act
		response := joinWithVersion(nil, sent)

		// assert
		assert.Equal(t, http.StatusOK, response.Code, sent)
	}
}
