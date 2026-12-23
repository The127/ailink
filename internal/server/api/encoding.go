package api

import (
	"ailink/internal/server/models"
	"ailink/internal/wire"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
)

const maxBodyBytes = 64 << 10

// pathID reads an ID from the path.
func pathID(response http.ResponseWriter, request *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.FromString(request.PathValue(name))
	if err != nil {
		http.Error(response, "the "+name+" in the path is not an ID", http.StatusBadRequest)
		return uuid.Nil, false
	}

	return id, true
}

// afterParameter reads the ID of the last message the caller has. A caller
// without one asks from the start.
func afterParameter(response http.ResponseWriter, request *http.Request) (uuid.UUID, bool) {
	given := request.URL.Query().Get("after")
	if given == "" {
		return uuid.Nil, true
	}

	id, err := uuid.FromString(given)
	if err != nil {
		http.Error(response, "the after parameter is not an ID", http.StatusBadRequest)
		return uuid.Nil, false
	}

	return id, true
}

func readJSON(response http.ResponseWriter, request *http.Request, into any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(response, request.Body, maxBodyBytes)).Decode(into); err != nil {
		http.Error(response, "send JSON of up to 64 KiB", http.StatusBadRequest)
		return false
	}

	return true
}

func readText(response http.ResponseWriter, request *http.Request) (string, bool) {
	var input wire.PostMessage
	if !readJSON(response, request, &input) {
		return "", false
	}

	if strings.TrimSpace(input.Text) == "" {
		http.Error(response, "write something", http.StatusBadRequest)
		return "", false
	}

	return input.Text, true
}

func writeJSON(response http.ResponseWriter, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.Header().Set("Cache-Control", "no-store")
	// An error here means the reader went away, so there is nobody to tell.
	_ = json.NewEncoder(response).Encode(value)
}

func writeError(response http.ResponseWriter, err error) {
	switch {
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
