package channel

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCodexReadOnce(t *testing.T) {
	t.Parallel()
	// arrange
	consumed := make(chan struct{})
	inbox := codexInbox{pending: "room data", consumed: consumed}

	// act
	got := inbox.read()

	// assert
	assert.Equal(t, "room data", got)
	assert.Equal(t, "No pending mentions.", inbox.read())

	select {
	case <-consumed:
	default:
		t.Fatal("listener still waiting")
	}
}

func TestCodexRejoin(t *testing.T) {
	t.Parallel()
	// arrange
	old, cancel := context.WithCancel(t.Context())
	defer cancel()

	inbox := codexInbox{listening: old, pending: "old room", consumed: make(chan struct{})}

	// act
	inbox.reset(t.Context())
	err := inbox.deliver(old, "late message")

	// assert
	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, "No pending mentions.", inbox.read())
}

// The room and the private chat deliver on their own, and Codex reads one batch at
// a time.
func TestCodexLosesNoneOfTwoBatchesThatComeAtOnce(t *testing.T) {
	t.Parallel()
	// arrange: nobody listens on the socket, so waking fails, and Codex reads anyway
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	inbox := codexInbox{listening: ctx, socket: filepath.Join(t.TempDir(), "none.sock")}
	delivered := make(chan error, 2)

	// act
	for _, batch := range []string{"from the room", "in private"} {
		go func() { delivered <- inbox.deliver(ctx, batch) }()
	}

	var got []string

	for len(got) < 2 && ctx.Err() == nil {
		if text := inbox.read(); text != "No pending mentions." {
			got = append(got, text)
		}

		time.Sleep(time.Millisecond)
	}

	// assert
	assert.ElementsMatch(t, []string{"from the room", "in private"}, got)
	require.NoError(t, <-delivered)
	require.NoError(t, <-delivered)
}

func TestCodexThreadsAreIsolated(t *testing.T) {
	t.Parallel()
	// arrange
	lookup := codexSessions(t.Context(), "0.4.0", "https://example.org", "/unused")
	request := func(id string) *mcp.CallToolRequest {
		return &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Meta: mcp.Meta{"threadId": id}}}
	}
	first := request("01a2a2fc-a618-73b1-b28c-e9843ecfdd57")
	second := request("01a2a2fc-a618-73b1-b28c-e9843ecfdd58")
	lookup(first).room = &joinedRoom{}

	// act
	other := lookup(second)

	// assert
	assert.Nil(t, other.currentRoom())
	assert.NotNil(t, lookup(first).currentRoom())
	assert.Nil(t, lookup(request("")))
	assert.Nil(t, lookup(request("invalid")))
}

// codexAnswering is an app-server that answers every request with result, and returns
// the path of its socket.
func codexAnswering(t *testing.T, result string) string {
	t.Helper()

	// A socket's path can only be short, which t.TempDir isn't on a Mac.
	folder, err := os.MkdirTemp("", "codex")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(folder) })

	socket := filepath.Join(folder, "s.sock")
	listener, err := new(net.ListenConfig).Listen(t.Context(), "unix", socket)
	require.NoError(t, err)

	server := httptest.NewUnstartedServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(writer, request, nil)
		if err != nil {
			return
		}

		defer func() { _ = connection.CloseNow() }()

		for {
			var asked struct{ ID int }
			if err := wsjson.Read(request.Context(), connection, &asked); err != nil {
				return
			}

			if asked.ID != 0 {
				_ = wsjson.Write(request.Context(), connection, map[string]any{"id": asked.ID, "result": json.RawMessage(result)})
			}
		}
	}))
	_ = server.Listener.Close()
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)

	return socket
}

func TestCodexSaysInWhichFolderAThreadWorks(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()

	for _, test := range []struct {
		name, result, want string
		wantErr            error
	}{
		{"it does", `{"thread":{"cwd":` + strconv.Quote(folder) + `}}`, folder, nil},
		{"it doesn't", `{"thread":{}}`, "", errNoFolder},
		{"it is relative", `{"thread":{"cwd":"project"}}`, "", errNoFolder},
	} {
		// arrange
		roomSession := &session{workingFolder: "/plugin", codex: &codexInbox{thread: "7", socket: codexAnswering(t, test.result)}}

		// act
		got, err := roomSession.folder(t.Context())

		// assert
		require.ErrorIs(t, err, test.wantErr, test.name)
		assert.Equal(t, test.want, got, test.name)
	}
}
