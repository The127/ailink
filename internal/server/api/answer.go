package api

import (
	"encoding/json"
	"errors"
	"net/http"
)

// handler returns what to answer, or an error.
type handler func(request *http.Request) (any, error)

// answer turns a handler into one that net/http can call. It writes what the
// handler returns, either the answer as JSON or the error.
func answer(handle handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		reply, err := handle(request)

		switch {
		case errors.Is(err, errReaderLeft):
			// There is nobody to answer, and it is no failure to log.
		case err != nil:
			writeError(response, err)
		default:
			writeJSON(response, reply)
		}
	})
}

func writeJSON(response http.ResponseWriter, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.Header().Set("Cache-Control", "no-store")
	// An error here means the reader went away, so there is nobody to tell.
	_ = json.NewEncoder(response).Encode(value)
}
