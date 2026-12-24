package channel_test

import (
	"ailink/internal/wire"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEveryRequestTellsTheVersionOfTheProgram(t *testing.T) {
	t.Parallel()

	// arrange
	type sentRequest struct{ route, version string }

	sent := make(chan sentRequest, 4)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		sent <- sentRequest{request.Method + " " + request.URL.Path, request.Header.Get(wire.VersionHeader)}

		switch {
		case request.URL.Path == "/api/join":
			_, _ = writer.Write([]byte(`{"name":"karo/api","owner":"karo","token":"t"}`))
		case request.Method == http.MethodPost:
			_, _ = writer.Write([]byte(`{}`))
		default:
			<-request.Context().Done()
		}
	}))
	t.Cleanup(server.Close)
	ctx := testContext(t)
	session := startSession(ctx, t, server.URL)

	// act
	session.callTool("join_room", map[string]string{"code": "ABCD-EFGH"})
	session.callTool("post_message", map[string]string{"text": "hi"})

	// assert
	assert.ElementsMatch(t, []sentRequest{
		{"POST /api/join", "0.4.0"},
		{"GET /api/agent/messages", "0.4.0"},
		{"GET /api/agent/private-messages", "0.4.0"},
		{"POST /api/agent/messages", "0.4.0"},
	}, []sentRequest{<-sent, <-sent, <-sent, <-sent})
}

func TestTheSessionShowsWhyTheServerRefusesAnOldProgram(t *testing.T) {
	t.Parallel()

	// arrange
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		http.Error(writer, "update the plugin", http.StatusUpgradeRequired)
	}))
	t.Cleanup(server.Close)
	session := startSession(testContext(t), t, server.URL)

	// act
	reply := session.callTool("join_room", map[string]string{"code": "ABCD-EFGH"})

	// assert
	assert.Contains(t, reply, "ailink: 426 Upgrade Required: update the plugin")
}
