package channel_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPrivateMessageThatWasNotDeliveredIsDeliveredAgain(t *testing.T) {
	t.Parallel()

	const messageID = "01a3f2c0-0000-7000-8000-000000000017"

	// arrange
	ctx := testContext(t)
	lastSeen := make(chan string, 10)
	routes := http.NewServeMux()
	routes.HandleFunc("POST /api/join", func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{"name":"karo/api","owner":"karo","token":"t"}`))
	})
	routes.HandleFunc("GET /api/agent/messages", func(_ http.ResponseWriter, request *http.Request) { <-request.Context().Done() })
	routes.HandleFunc("GET /api/agent/private-messages", func(writer http.ResponseWriter, request *http.Request) {
		after := request.URL.Query().Get("after")
		lastSeen <- after

		if after != "" {
			<-request.Context().Done()
			return
		}

		_, _ = fmt.Fprintf(writer, `[{"id":%q,"author":"karo","text":"between us"}]`, messageID)
	})

	server := httptest.NewServer(routes)
	t.Cleanup(server.Close)

	sessionSide, serverSide := mcp.NewInMemoryTransports()
	session := startSessionOver(ctx, t, server.URL, sessionSide, failingOnce{serverSide})

	// act
	session.join()
	notification := session.receive()

	// assert
	assert.Contains(t, notification, "between us")

	for _, want := range []string{"", "", messageID} {
		select {
		case got := <-lastSeen:
			assert.Equal(t, want, got)
		case <-ctx.Done():
			require.NoError(t, ctx.Err())
		}
	}
}

func TestAMentionStillArrivesFromAServerWithoutPrivateChats(t *testing.T) {
	t.Parallel()

	// arrange
	asked := make(chan struct{}, 10)
	routes := http.NewServeMux()
	routes.HandleFunc("POST /api/join", func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{"name":"karo/api","owner":"karo","token":"t"}`))
	})
	routes.HandleFunc("GET /api/agent/messages", func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Query().Get("after") != "" {
			<-request.Context().Done()
			return
		}

		<-asked

		_, _ = fmt.Fprintf(writer, `[{"id":%q,"author":"karo","text":"@karo/api why?"}]`, mentionID)
	})
	routes.HandleFunc("GET /api/agent/private-messages", func(writer http.ResponseWriter, request *http.Request) {
		asked <- struct{}{}

		http.NotFound(writer, request)
	})

	server := httptest.NewServer(routes)
	t.Cleanup(server.Close)

	session := startSession(testContext(t), t, server.URL)

	// act
	session.join()
	notification := session.receive()

	// assert
	assert.Contains(t, notification, "@karo/api why?")
}
