package api

import (
	"ailink/internal/server/models"
	"errors"
	"log"
	"net/http"
)

// errReaderLeft says that the caller stopped waiting for the answer.
var errReaderLeft = errors.New("the reader went away")

// refusal is an error about the request itself. The caller gets to read its
// text, so it never holds the text of another error.
type refusal struct {
	status int
	text   string
}

func (refused refusal) Error() string {
	return refused.text
}

// badRequest refuses a request that has a mistake in it.
func badRequest(text string) error {
	return refusal{status: http.StatusBadRequest, text: text}
}

// unauthorized refuses a caller who has not proven who they are.
func unauthorized(text string) error {
	return refusal{status: http.StatusUnauthorized, text: text}
}

// writeError shows the caller only errors that are meant for them. All others
// go to the log.
func writeError(response http.ResponseWriter, err error) {
	var refused refusal

	switch {
	case errors.As(err, &refused):
		http.Error(response, refused.text, refused.status)
	case errors.Is(err, models.ErrNoRoom), errors.Is(err, models.ErrNoMessage), errors.Is(err, models.ErrNoAgent), errors.Is(err, models.ErrNoQuestion):
		http.Error(response, err.Error(), http.StatusNotFound)
	case errors.Is(err, models.ErrApproved):
		http.Error(response, err.Error(), http.StatusConflict)
	case errors.Is(err, models.ErrBadCode):
		http.Error(response, err.Error(), http.StatusForbidden)
	default:
		log.Print(err)
		http.Error(response, "the server failed, see its log", http.StatusInternalServerError)
	}
}
