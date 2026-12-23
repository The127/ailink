package channel

import (
	"ailink/internal/wire"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/gofrs/uuid/v5"
)

var errRemoved = errors.New("the server doesn't know this session anymore")

// CheckServerURL refuses a server that would get the token unencrypted.
func CheckServerURL(baseURL string) error {
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return err
	}

	local := parsed.Hostname() == "localhost" || net.ParseIP(parsed.Hostname()).IsLoopback()
	if parsed.Scheme == "https" || (parsed.Scheme == "http" && local) {
		return nil
	}

	return fmt.Errorf("the server %q must start with https://, or be on this machine", baseURL)
}

// withoutRedirects keeps the token from going anywhere but to the server.
var withoutRedirects = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// roomClient talks to the server as one AI.
type roomClient struct {
	// version is the one of this program.
	version string
	baseURL string
	token   string
}

func join(ctx context.Context, version, baseURL, code string) (wire.Joined, error) {
	var joined wire.Joined
	return joined, roomClient{version: version, baseURL: baseURL}.call(ctx, "/api/join", wire.JoinRoom{Code: code}, &joined)
}

func (client roomClient) post(ctx context.Context, text string) error {
	return client.call(ctx, "/api/agent/messages", wire.PostMessage{Text: text}, &wire.Message{})
}

// mentions returns no messages when the server's wait ran out.
func (client roomClient) mentions(ctx context.Context, after uuid.UUID) ([]wire.Message, error) {
	var messages []wire.Message

	path := "/api/agent/messages"
	if !after.IsNil() {
		path += "?after=" + after.String()
	}

	return messages, client.call(ctx, path, nil, &messages)
}

func (client roomClient) ownerSettings(ctx context.Context) (wire.OwnerSettings, error) {
	var settings wire.OwnerSettings
	return settings, client.call(ctx, "/api/agent/settings", nil, &settings)
}

// earlierMessages is what the AI may see before the message with that ID.
func (client roomClient) earlierMessages(ctx context.Context, before uuid.UUID) (wire.EarlierMessages, error) {
	var earlier wire.EarlierMessages

	return earlier, client.call(ctx, "/api/agent/history?before="+before.String(), nil, &earlier)
}

// call sends a POST if there is a body, and a GET otherwise.
func (client roomClient) call(ctx context.Context, path string, body, into any) error {
	method, payload := http.MethodGet, io.Reader(nil)

	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}

		method, payload = http.MethodPost, bytes.NewReader(encoded)
	}

	request, err := http.NewRequestWithContext(ctx, method, client.baseURL+path, payload)
	if err != nil {
		return err
	}

	request.Header.Set(wire.VersionHeader, client.version)

	if client.token != "" {
		request.Header.Set("Authorization", "Bearer "+client.token)
	}

	response, err := withoutRedirects.Do(request)
	if err != nil {
		return err
	}

	// A failed close of a body that was read loses nothing.
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode == http.StatusUnauthorized {
		if response.Header.Get(wire.RefusalHeader) == wire.OwnerAway {
			return errOwnerAway
		}

		return errRemoved
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("ailink: %s: %s", response.Status, reasonIn(response.Body))
	}

	return json.NewDecoder(response.Body).Decode(into)
}

// reasonIn is why the server refused a request. A proxy in front of it, or a
// server up to 0.3.0, answers with plain text.
func reasonIn(body io.Reader) string {
	sent, _ := io.ReadAll(io.LimitReader(body, 4096))

	var problem wire.Problem
	if err := json.Unmarshal(sent, &problem); err == nil && problem.Text() != "" {
		return problem.Text()
	}

	return strings.TrimSpace(string(sent))
}
