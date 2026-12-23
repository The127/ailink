package api

import (
	"ailink/internal/server/models"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func callAnswer(body string, handle handler) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	answer(handle).ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))

	return response
}

func TestAnswerWritesWhatTheHandlerReturns(t *testing.T) {
	t.Parallel()

	// act
	response := callAnswer("", func(*http.Request) (any, error) { return []string{"hi"}, nil })

	// assert
	assert.Equal(t, http.StatusOK, response.Code)
	assert.Equal(t, "[\"hi\"]\n", response.Body.String())
	assert.Equal(t, "application/json", response.Header().Get("Content-Type"))
	assert.Equal(t, "no-store", response.Header().Get("Cache-Control"))
}

func TestAnswerShowsAnErrorThatIsMeantForTheCaller(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		err        error
		wantStatus int
		wantBody   string
	}{
		{badRequest("write something"), http.StatusBadRequest, "write something\n"},
		{unauthorized("log in first"), http.StatusUnauthorized, "log in first\n"},
		{models.ErrNoRoom, http.StatusNotFound, "there is no such room\n"},
	} {
		// act
		response := callAnswer("", func(*http.Request) (any, error) { return "not this", test.err })

		// assert
		assert.Equal(t, test.wantStatus, response.Code)
		assert.Equal(t, test.wantBody, response.Body.String())
	}
}

// It can't run in parallel, because it reads the log.
func TestAnswerLogsAnInternalErrorAndHidesItsText(t *testing.T) {
	// arrange
	var logged strings.Builder

	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	internalError := fmt.Errorf("reading the rooms: %w", errors.New("the password is hunter2"))

	// act
	response := callAnswer("", func(*http.Request) (any, error) { return "half a result", internalError })

	// assert
	assert.Equal(t, http.StatusInternalServerError, response.Code)
	assert.Equal(t, "the server failed, see its log\n", response.Body.String())
	assert.Contains(t, logged.String(), internalError.Error())
}

// It can't run in parallel, because it reads the log.
func TestAnswerKeepsQuietWhenTheReaderLeft(t *testing.T) {
	// arrange
	var logged strings.Builder

	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)

	// act
	response := callAnswer("", func(*http.Request) (any, error) { return "nobody reads this", errReaderLeft })

	// assert
	assert.Empty(t, response.Body.String())
	assert.Empty(t, logged.String())
}
