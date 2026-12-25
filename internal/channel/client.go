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
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// mostImageBytes is more than the server lets anyone upload.
const mostImageBytes = 10 << 20

var (
	errRemoved = errors.New("the server doesn't know this session anymore")
	errNoImage = errors.New("the server's answer is no image")
	// errNotFound also stands for a route that an older server doesn't have.
	errNotFound = errors.New("404 Not Found")
	errTooLarge = errors.New("413 Request Entity Too Large")
)

// refusedError is an answer of the server with an error status.
type refusedError struct {
	status  int
	message string
}

func (refused refusedError) Error() string { return refused.message }

// Is makes a 404 an errNotFound and a 413 an errTooLarge.
func (refused refusedError) Is(target error) bool {
	return target == errNotFound && refused.status == http.StatusNotFound ||
		target == errTooLarge && refused.status == http.StatusRequestEntityTooLarge
}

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

func (client roomClient) post(ctx context.Context, message wire.PostAsAgent) (wire.Message, error) {
	var posted wire.Message

	return posted, client.call(ctx, "/api/agent/messages", message, &posted)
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

func (client roomClient) postPrivately(ctx context.Context, message wire.PostPrivateMessage) error {
	return client.call(ctx, "/api/agent/private-messages", message, &wire.PrivateMessage{})
}

// privateMessages returns no messages when the server's wait ran out.
func (client roomClient) privateMessages(ctx context.Context, after uuid.UUID) ([]wire.PrivateMessage, error) {
	var messages []wire.PrivateMessage

	path := "/api/agent/private-messages"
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

func (client roomClient) image(ctx context.Context, imageID uuid.UUID) (*mcp.ImageContent, error) {
	response, err := client.send(ctx, "/api/agent/images/"+imageID.String(), nil)
	if err != nil {
		return nil, err
	}

	defer func() { _ = response.Body.Close() }()

	content, err := io.ReadAll(io.LimitReader(response.Body, mostImageBytes+1))
	if err != nil {
		return nil, err
	}

	// A proxy in front of the server can answer with a page of its own.
	contentType := response.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "image/") || len(content) > mostImageBytes {
		return nil, errNoImage
	}

	return &mcp.ImageContent{Data: content, MIMEType: contentType}, nil
}

func (client roomClient) askPermission(ctx context.Context, request wire.AskPermission) (wire.AskedPermission, error) {
	var asked wire.AskedPermission

	return asked, client.call(ctx, "/api/agent/permission-requests", request, &asked)
}

// permissionVerdict is empty when the server's wait ran out.
func (client roomClient) permissionVerdict(ctx context.Context, requestID uuid.UUID) (wire.PermissionVerdict, error) {
	var verdict wire.PermissionVerdict

	return verdict, client.call(ctx, "/api/agent/permission-requests/"+requestID.String()+"/verdict", nil, &verdict)
}

// call sends a request like send, and reads the answer from JSON.
func (client roomClient) call(ctx context.Context, path string, body, into any) error {
	response, err := client.send(ctx, path, body)
	if err != nil {
		return err
	}

	// A failed close of a body that was read loses nothing.
	defer func() { _ = response.Body.Close() }()

	return json.NewDecoder(response.Body).Decode(into)
}

// send sends a POST if there is a body, and a GET otherwise. The caller closes the
// body of the answer.
func (client roomClient) send(ctx context.Context, path string, body any) (*http.Response, error) {
	method, payload := http.MethodGet, io.Reader(nil)

	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}

		method, payload = http.MethodPost, bytes.NewReader(encoded)
	}

	request, err := http.NewRequestWithContext(ctx, method, client.baseURL+path, payload)
	if err != nil {
		return nil, err
	}

	request.Header.Set(wire.VersionHeader, client.version)

	if client.token != "" {
		request.Header.Set("Authorization", "Bearer "+client.token)
	}

	response, err := withoutRedirects.Do(request)
	if err != nil {
		return nil, err
	}

	if response.StatusCode == http.StatusOK {
		return response, nil
	}

	defer func() { _ = response.Body.Close() }()

	return nil, refusalIn(response)
}

func refusalIn(response *http.Response) error {
	if response.StatusCode == http.StatusUnauthorized {
		if response.Header.Get(wire.RefusalHeader) == wire.OwnerAway {
			return errOwnerAway
		}

		return errRemoved
	}

	return refusedError{status: response.StatusCode, message: fmt.Sprintf("ailink: %s: %s", response.Status, reasonIn(response.Body))}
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
