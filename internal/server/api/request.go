package api

import (
	"ailink/internal/wire"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
)

// pathID reads an ID from the path.
func pathID(request *http.Request, name string) (uuid.UUID, error) {
	id, err := uuid.FromString(request.PathValue(name))
	if err != nil {
		return uuid.Nil, badRequest("the " + name + " in the path is not an ID")
	}

	return id, nil
}

// afterParameter reads the ID of the last message the caller has. A caller
// without one asks from the start.
func afterParameter(request *http.Request) (uuid.UUID, error) {
	given := request.URL.Query().Get("after")
	if given == "" {
		return uuid.Nil, nil
	}

	id, err := uuid.FromString(given)
	if err != nil {
		return uuid.Nil, badRequest("the after parameter is not an ID")
	}

	return id, nil
}

// readJSON reads the body, which is one of the requests in the wire package.
func readJSON[Body any](request *http.Request) (Body, error) {
	var body Body
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		return body, badRequest("send JSON of up to 64 KiB")
	}

	return body, nil
}

// readText reads the text of a message to post.
func readText(request *http.Request) (string, error) {
	input, err := readJSON[wire.PostMessage](request)
	if err != nil {
		return "", err
	}

	if strings.TrimSpace(input.Text) == "" {
		return "", badRequest("write something")
	}

	return input.Text, nil
}
