package api

import (
	"ailink/internal/wire"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
)

// requestWith is a request whose body is a Body, one of the requests in the
// wire package.
type requestWith[Body any] struct {
	*http.Request
}

// pathID reads an ID from the path.
func (request requestWith[Body]) pathID(name string) (uuid.UUID, error) {
	id, err := uuid.FromString(request.PathValue(name))
	if err != nil {
		return uuid.Nil, badRequest("the " + name + " in the path is not an ID")
	}

	return id, nil
}

var afterParameter = queryParameter{name: "after", description: "The ID of the last message you have. Leave it out to read from the start."}

// afterID is the last message the caller has. A caller without one asks from
// the start.
func (request requestWith[Body]) afterID() (uuid.UUID, error) {
	given := request.URL.Query().Get(afterParameter.name)
	if given == "" {
		return uuid.Nil, nil
	}

	id, err := uuid.FromString(given)
	if err != nil {
		return uuid.Nil, badRequest("the after parameter is not an ID")
	}

	return id, nil
}

func (request requestWith[Body]) readBody() (Body, error) {
	var body Body
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		return body, badRequest("send JSON of up to 64 KiB")
	}

	return body, nil
}

// readText reads the text of a message to post.
func readText(request requestWith[wire.PostMessage]) (string, error) {
	input, err := request.readBody()
	if err != nil {
		return "", err
	}

	if strings.TrimSpace(input.Text) == "" {
		return "", badRequest("write something")
	}

	return input.Text, nil
}
