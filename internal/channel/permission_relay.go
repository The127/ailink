package channel

import (
	"ailink/internal/wire"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"github.com/Masterminds/semver/v3"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// permissionLimit is how long the owner can answer in the browser. Claude Code
// doesn't say when they answered in the terminal, so the wait has to end by itself.
const permissionLimit = 10 * time.Minute

// permissionRelay lets the owner of a session allow or deny its tool calls in the
// browser. A session only has one if its user turned it on.
type permissionRelay struct {
	roomSession *session

	mutex sync.Mutex
	// asked holds, by Claude Code's ID, how to stop waiting for each request so far.
	asked map[string]context.CancelFunc
}

// permissionRequest is what Claude Code sends when its permission dialog opens.
type permissionRequest struct {
	RequestID    string `json:"request_id"`
	ToolName     string `json:"tool_name"`
	Description  string `json:"description"`
	InputPreview string `json:"input_preview"`
}

// relayingConnection takes the permission requests out of what Claude Code sends,
// because the SDK drops every notification that isn't part of MCP.
type relayingConnection struct {
	mcp.Connection

	relay *permissionRelay
	// clientVersion is the one of Claude Code, once it has introduced itself. Only
	// Read uses it, which the SDK never calls twice at once.
	clientVersion string
	// userTurnedItOn is false until Claude Code has introduced itself as a version
	// in which no repository can turn the relay on.
	userTurnedItOn bool
}

func newRelayingConnection(connection mcp.Connection, roomSession *session) *relayingConnection {
	return &relayingConnection{
		Connection: connection,
		relay:      &permissionRelay{roomSession: roomSession, asked: map[string]context.CancelFunc{}},
	}
}

// Read implements mcp.Connection.
func (connection *relayingConnection) Read(ctx context.Context) (jsonrpc.Message, error) {
	for {
		message, err := connection.Connection.Read(ctx)
		if err != nil {
			return message, err
		}

		sent, isRequest := message.(*jsonrpc.Request)
		if !isRequest {
			return message, nil
		}

		switch sent.Method {
		case "initialize":
			connection.clientVersion = clientVersionIn(sent.Params)

			connection.userTurnedItOn = keepsOptionsFromRepositories(connection.clientVersion)
			if !connection.userTurnedItOn {
				connection.relay.roomSession.warning += ignoredPermissionsWarning
			}

			return message, nil
		case "notifications/claude/channel/permission_request":
			if !connection.userTurnedItOn {
				continue
			}

			var request permissionRequest
			if err := json.Unmarshal(sent.Params, &request); err != nil {
				log.Printf("reading a permission request: %v", err)
				continue
			}

			connection.relay.start(request, connection.clientVersion)
		default:
			return message, nil
		}
	}
}

// clientVersionIn is empty if Claude Code didn't say its version.
func clientVersionIn(initializeParams json.RawMessage) string {
	var introduction struct {
		ClientInfo struct {
			Version string `json:"version"`
		} `json:"clientInfo"`
	}

	// The SDK refuses what can't be read.
	_ = json.Unmarshal(initializeParams, &introduction)

	return introduction.ClientInfo.Version
}

// ignoresConfigFolderOfRepositories is the first Claude Code in which a
// repository can neither set a plugin's options, which 2.1.207 stopped, nor choose
// the folder that Claude Code reads the user's settings from.
var ignoresConfigFolderOfRepositories = semver.MustParse("2.1.251")

// keepsOptionsFromRepositories says whether a plugin's option can only come from
// the user or their organization. If that isn't certain, it is false.
func keepsOptionsFromRepositories(clientVersion string) bool {
	version, err := semver.NewVersion(clientVersion)

	return err == nil && !version.LessThan(ignoresConfigFolderOfRepositories)
}

// start asks the owner in the room that the session is in now. Without a room,
// the request stays in the terminal.
func (relay *permissionRelay) start(request permissionRequest, clientVersion string) {
	room := relay.roomSession.currentRoom()
	if room == nil {
		return
	}

	// Leaving the room ends the wait, because its server speaks only for that room.
	waiting, stopWaiting := context.WithTimeout(room.listening, permissionLimit)
	if !relay.remember(request.RequestID, stopWaiting) {
		stopWaiting()
		return
	}

	go func() {
		defer stopWaiting()

		err := relay.relay(waiting, room.client, request, clientVersion)
		if err != nil && waiting.Err() == nil {
			log.Printf("asking for a permission in the browser: %v", err)
		}
	}()
}

// remember refuses an ID that was there before, and stops waiting for the first
// request with it. A verdict names only the ID, so it could allow the wrong call.
func (relay *permissionRelay) remember(requestID string, stopWaiting context.CancelFunc) bool {
	relay.mutex.Lock()
	defer relay.mutex.Unlock()

	if stopWaitingForFirst, repeated := relay.asked[requestID]; repeated {
		stopWaitingForFirst()
		return false
	}

	relay.asked[requestID] = stopWaiting

	return true
}

// relay asks the owner and passes the verdict on, once. The server never learns
// Claude Code's ID, so it can only answer what this asks.
func (relay *permissionRelay) relay(ctx context.Context, client roomClient, request permissionRequest, clientVersion string) error {
	complete := showsAllArguments(request.InputPreview, clientVersion)

	asked, err := client.askPermission(ctx, wire.AskPermission{
		Tool: request.ToolName, Description: request.Description, Arguments: request.InputPreview, ArgumentsComplete: complete,
	})
	if err != nil {
		return err
	}

	verdict, err := waitForVerdict(ctx, client, asked)
	if err != nil {
		return err
	}

	switch {
	case verdict == wire.Deny:
	case verdict == wire.Allow && complete:
	default:
		return fmt.Errorf("the server answered %q, which it can't", verdict)
	}

	if ctx.Err() != nil {
		return ctx.Err()
	}

	return relay.sendVerdict(ctx, request.RequestID, verdict)
}

// waitForVerdict asks again while the server can't be reached. A refusal ends it,
// because the request is closed then or the session has no access anymore.
func waitForVerdict(ctx context.Context, client roomClient, asked wire.AskedPermission) (string, error) {
	for ctx.Err() == nil {
		answer, err := client.permissionVerdict(ctx, asked.ID)

		var refused refusedError

		switch {
		case errors.Is(err, errRemoved), errors.Is(err, errOwnerAway):
			return "", err
		case errors.As(err, &refused) && refused.status >= http.StatusBadRequest && refused.status < http.StatusInternalServerError:
			return "", err
		case err != nil:
			waitBeforeRetry(ctx)
		case answer.Verdict != "":
			return answer.Verdict, nil
		}
	}

	return "", ctx.Err()
}

func (relay *permissionRelay) sendVerdict(ctx context.Context, requestID, verdict string) error {
	params, err := json.Marshal(map[string]string{"request_id": requestID, "behavior": verdict})
	if err != nil {
		return err
	}

	return relay.roomSession.connection.Write(ctx, &jsonrpc.Request{Method: "notifications/claude/channel/permission", Params: params})
}

// marksWhatItShortens is the first Claude Code that says in the text what it left out.
var marksWhatItShortens = semver.MustParse("2.1.211")

// oldPreviewLimit is where earlier versions cut the arguments, in UTF-16 units.
const oldPreviewLimit = 200

// showsAllArguments says whether Claude Code sent the arguments in full. If that
// isn't certain, they count as shortened. An AI can write the marks itself, but
// then its call only can't be allowed in the browser.
func showsAllArguments(preview, clientVersion string) bool {
	if preview == "" || strings.Contains(preview, "⋯") || strings.Contains(preview, "(value unserializable)") {
		return false
	}

	version, err := semver.NewVersion(clientVersion)
	if err == nil && !version.LessThan(marksWhatItShortens) {
		return true
	}

	return !strings.HasSuffix(preview, "…") && len(utf16.Encode([]rune(preview))) < oldPreviewLimit
}
