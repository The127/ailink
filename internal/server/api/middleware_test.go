package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLimitBodyLimitsWhatAHandlerCanRead(t *testing.T) {
	t.Parallel()

	// arrange
	var (
		read    []byte
		readErr error
	)

	reading := http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) { read, readErr = io.ReadAll(request.Body) })
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(strings.Repeat("x", maxBodyBytes+1)))

	// act
	limitBody(reading).ServeHTTP(httptest.NewRecorder(), request)

	// assert
	assert.Error(t, readErr)
	assert.Len(t, read, maxBodyBytes)
}
