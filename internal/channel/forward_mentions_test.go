package channel_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const mentionID = "01a3f2c0-0000-7000-8000-000000000007"

// startServer lets every session join, and answers its request for mentions with waitForMentions.
func startServer(t *testing.T, waitForMentions http.HandlerFunc) string {
	t.Helper()

	routes := http.NewServeMux()
	routes.HandleFunc("POST /api/join", func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{"name":"karo/api","owner":"karo","token":"t"}`))
	})
	routes.HandleFunc("POST /api/agent/messages", func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{}`))
	})
	routes.HandleFunc("GET /api/agent/messages", waitForMentions)
	routes.HandleFunc("GET /api/agent/private-messages", func(_ http.ResponseWriter, request *http.Request) {
		<-request.Context().Done()
	})

	server := httptest.NewServer(routes)
	t.Cleanup(server.Close)

	return server.URL
}

func testContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)

	return ctx
}

// failingOnce loses the first channel notification.
type failingOnce struct {
	mcp.Transport
}

func (transport failingOnce) Connect(ctx context.Context) (mcp.Connection, error) {
	connection, err := transport.Transport.Connect(ctx)

	return &failingOnceConnection{Connection: connection}, err
}

type failingOnceConnection struct {
	mcp.Connection
	failed atomic.Bool
}

func (connection *failingOnceConnection) Write(ctx context.Context, message jsonrpc.Message) error {
	request, isRequest := message.(*jsonrpc.Request)
	if isRequest && request.Method == "notifications/claude/channel" && connection.failed.CompareAndSwap(false, true) {
		return errors.New("lost")
	}

	return connection.Connection.Write(ctx, message)
}

func TestAMentionThatWasNotDeliveredIsDeliveredAgain(t *testing.T) {
	t.Parallel()

	// arrange
	ctx := testContext(t)
	lastSeen := make(chan string, 10)
	baseURL := startServer(t, func(writer http.ResponseWriter, request *http.Request) {
		after := request.URL.Query().Get("after")
		lastSeen <- after

		if after != "" {
			<-request.Context().Done()
			return
		}

		_, _ = fmt.Fprintf(writer, `[{"id":%q,"author":"sam","text":"@karo/api why?"}]`, mentionID)
	})
	sessionSide, serverSide := mcp.NewInMemoryTransports()
	session := startSessionOver(ctx, t, baseURL, sessionSide, failingOnce{serverSide})

	// act
	session.join()
	notification := session.receive()

	// assert
	assert.Contains(t, notification, "@karo/api why?")

	for _, want := range []string{"", "", mentionID} {
		select {
		case got := <-lastSeen:
			assert.Equal(t, want, got)
		case <-ctx.Done():
			require.NoError(t, ctx.Err())
		}
	}
}

func TestARemovedSessionIsToldOnce(t *testing.T) {
	t.Parallel()

	// arrange
	var requests atomic.Int32

	session := startSession(testContext(t), t, startServer(t, func(writer http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		writer.WriteHeader(http.StatusUnauthorized)
	}))

	// act
	session.callToolWithoutWaiting(2, "join_room", map[string]string{"code": "ABCD-EFGH"})
	// The notification can overtake the answer to join_room.
	replies := session.receive() + session.receive()
	next := session.hook("PreToolUse", "default")

	// assert
	assert.Equal(t, 1, strings.Count(replies, "You were removed from the room, the room was deleted, or another session took your place."))
	assert.Contains(t, next, `"text":"{}"`)
	assert.Equal(t, int32(1), requests.Load())
}

func TestASessionWhoseOwnerIsAwayIsToldWhyAndStopsAsking(t *testing.T) {
	t.Parallel()

	const reason = "your user hasn't used ailink in the browser for too long"

	// arrange
	var requests atomic.Int32

	refuse := func(writer http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		writer.Header().Set("Ailink-Refusal", "owner-away")
		http.Error(writer, "anything", http.StatusUnauthorized)
	}
	routes := http.NewServeMux()
	routes.HandleFunc("POST /api/join", func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{"name":"karo/api","owner":"karo","token":"t"}`))
	})
	routes.HandleFunc("/api/agent/messages", refuse)

	server := httptest.NewServer(routes)
	t.Cleanup(server.Close)
	session := startSession(testContext(t), t, server.URL)

	// act
	session.callToolWithoutWaiting(2, "join_room", map[string]string{"code": "ABCD-EFGH"})
	// The notification can overtake the answer to join_room.
	replies := session.receive() + session.receive()
	posted := session.callTool("post_message", map[string]string{"text": "hi"})

	// assert
	assert.Equal(t, 1, strings.Count(replies, reason))
	assert.NotContains(t, replies, "another session took your place")
	assert.Contains(t, posted, reason)
	assert.Contains(t, posted, `"isError":true`)
	assert.Equal(t, int32(2), requests.Load(), "one for the mentions and one for the post")
}

func TestJoiningAnotherRoomStopsListeningToTheFirst(t *testing.T) {
	t.Parallel()

	// arrange
	ctx := testContext(t)
	listening, stopped := make(chan struct{}, 2), make(chan struct{}, 2)
	session := startSession(ctx, t, startServer(t, func(_ http.ResponseWriter, request *http.Request) {
		listening <- struct{}{}

		<-request.Context().Done()

		stopped <- struct{}{}
	}))

	session.join()
	<-listening

	// act
	session.join()

	// assert
	select {
	case <-stopped:
	case <-ctx.Done():
		require.NoError(t, ctx.Err())
	}
}

// The race detector is what makes this test fail.
func TestToolsCanBeCalledAtTheSameTime(t *testing.T) {
	t.Parallel()

	// arrange
	session := startSession(testContext(t), t, startServer(t, func(_ http.ResponseWriter, request *http.Request) {
		<-request.Context().Done()
	}))
	session.join()

	// act
	const rounds = 20
	for round := range rounds {
		session.callToolWithoutWaiting(3*round+10, "join_room", map[string]string{"code": "ABCD-EFGH"})
		session.callToolWithoutWaiting(3*round+11, "post_message", map[string]string{"text": "hi"})
		session.callToolWithoutWaiting(3*round+12, "check_permission_mode", map[string]string{"permission_mode": "auto"})
	}

	// assert
	for range 3 * rounds {
		assert.NotContains(t, session.receive(), `"isError":true`)
	}
}
