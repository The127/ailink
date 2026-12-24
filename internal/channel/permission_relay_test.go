package channel_test

import (
	"ailink/internal/channel"
	"ailink/internal/wire"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const askedID = "01a3f2c0-0000-7000-8000-000000000009"

// permissionServer is an ailink server that hands every permission request to
// asked, and answers each question for the verdict with waitForVerdict.
type permissionServer struct {
	url   string
	asked chan wire.AskPermission
}

func startPermissionServer(t *testing.T, waitForVerdict http.HandlerFunc) permissionServer {
	t.Helper()

	asked := make(chan wire.AskPermission, 10)
	routes := http.NewServeMux()
	routes.HandleFunc("POST /api/join", func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{"name":"karo/api","owner":"karo","token":"t"}`))
	})
	routes.HandleFunc("GET /api/agent/messages", func(_ http.ResponseWriter, request *http.Request) { <-request.Context().Done() })
	routes.HandleFunc("POST /api/agent/permission-requests", func(writer http.ResponseWriter, request *http.Request) {
		var question wire.AskPermission

		_ = json.NewDecoder(request.Body).Decode(&question)
		asked <- question

		_, _ = fmt.Fprintf(writer, `{"id":%q}`, askedID)
	})
	routes.HandleFunc("GET /api/agent/permission-requests/"+askedID+"/verdict", waitForVerdict)

	server := httptest.NewServer(routes)
	t.Cleanup(server.Close)

	return permissionServer{url: server.URL, asked: asked}
}

// answering gives the same answer every time.
func answering(answer string) http.HandlerFunc {
	return func(writer http.ResponseWriter, _ *http.Request) { _, _ = writer.Write([]byte(answer)) }
}

// startWithPermissions starts a session of the Claude Code version, whose user
// turned the permissions in the browser on or didn't. It returns how the program
// introduced itself.
func startWithPermissions(ctx context.Context, t *testing.T, baseURL, claudeVersion string, turnedOn bool) (claudeCode, string) {
	t.Helper()

	sessionSide, serverSide := mcp.NewInMemoryTransports()
	config := channel.Config{Version: "0.4.0", BaseURL: baseURL, PermissionsInBrowser: turnedOn}

	go func() { _ = channel.Serve(ctx, serverSide, config) }()

	connection, err := sessionSide.Connect(ctx)
	require.NoError(t, err)

	session := newClaudeCode(ctx, t, connection)
	session.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"claude-code","version":%q}}}`, claudeVersion))
	introduction := session.receive()
	session.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)

	return session, introduction
}

func (claude claudeCode) openPermissionDialog(requestID, preview string) {
	claude.t.Helper()
	claude.openPermissionDialogFor(requestID, "Bash", "List files", preview)
}

func (claude claudeCode) openPermissionDialogFor(requestID, tool, description, preview string) {
	claude.t.Helper()

	params, err := json.Marshal(map[string]string{"request_id": requestID, "tool_name": tool, "description": description, "input_preview": preview})
	require.NoError(claude.t, err)
	claude.send(`{"jsonrpc":"2.0","method":"notifications/claude/channel/permission_request","params":` + string(params) + `}`)
}

// hearsNothing says whether the program sends nothing more for a moment.
func (claude claudeCode) hearsNothing() bool {
	if len(*claude.early) > 0 {
		return false
	}

	short, cancel := context.WithTimeout(claude.ctx, 200*time.Millisecond)
	defer cancel()

	_, err := claude.connection.Read(short)

	return err != nil
}

func (server permissionServer) wasAsked(t *testing.T) wire.AskPermission {
	t.Helper()

	select {
	case asked := <-server.asked:
		return asked
	case <-time.After(5 * time.Second):
		require.Fail(t, "the server wasn't asked")

		return wire.AskPermission{}
	}
}

func TestTheOwnersVerdictReachesClaudeCodeOnce(t *testing.T) {
	t.Parallel()

	for _, verdict := range []string{"allow", "deny"} {
		t.Run(verdict, func(t *testing.T) {
			t.Parallel()

			// arrange
			server := startPermissionServer(t, answering(`{"verdict":"`+verdict+`"}`))
			session, introduction := startWithPermissions(testContext(t), t, server.url, "2.1.358", true)
			session.join()

			// act
			session.openPermissionDialog("abcde", `{ "command": "ls" }`)

			asked := server.wasAsked(t)
			answered := session.receive()

			// assert
			assert.Contains(t, introduction, `"claude/channel/permission":{}`)
			assert.Equal(t, wire.AskPermission{Tool: "Bash", Description: "List files", Arguments: `{ "command": "ls" }`, ArgumentsComplete: true}, asked)
			assert.JSONEq(t, `{"jsonrpc":"2.0","method":"notifications/claude/channel/permission","params":{"request_id":"abcde","behavior":"`+verdict+`"}}`, answered)
			assert.True(t, session.hearsNothing())
		})
	}
}

// Claude Code also asks for the tools of this program, unless the session allows them.
func TestTheProgramsOwnToolsAreAskedForLikeAnyOther(t *testing.T) {
	t.Parallel()

	for tool, preview := range map[string]string{
		"mcp__plugin_ailink_ailink__look_at_image":        `{ "image_id": "01a3f2c0-0000-7000-8000-000000000004" }`,
		"mcp__plugin_ailink_ailink__post_private_message": `{ "text": "only you see this" }`,
	} {
		t.Run(tool, func(t *testing.T) {
			t.Parallel()

			// arrange
			server := startPermissionServer(t, answering(`{"verdict":"allow"}`))
			session, _ := startWithPermissions(testContext(t), t, server.url, "2.1.358", true)
			session.join()

			// act
			session.openPermissionDialogFor("abcde", tool, "", preview)

			asked := server.wasAsked(t)

			// assert
			assert.Equal(t, wire.AskPermission{Tool: tool, Arguments: preview, ArgumentsComplete: true}, asked)
			assert.Contains(t, session.receive(), `"behavior":"allow"`)
		})
	}
}

func TestASessionThatDidNotTurnItOnSendsNothingAndTakesNoVerdict(t *testing.T) {
	t.Parallel()

	// arrange: a server that would allow everything, and a Claude Code that asks although it shouldn't
	var questions atomic.Int32

	server := startPermissionServer(t, func(writer http.ResponseWriter, _ *http.Request) {
		questions.Add(1)

		_, _ = writer.Write([]byte(`{"verdict":"allow"}`))
	})
	session, introduction := startWithPermissions(testContext(t), t, server.url, "2.1.358", false)
	session.join()

	// act
	session.openPermissionDialog("abcde", `{ "command": "ls" }`)

	// assert
	assert.NotContains(t, introduction, "claude/channel/permission")
	assert.True(t, session.hearsNothing())
	assert.Empty(t, server.asked)
	assert.Zero(t, questions.Load())
}

func TestItStaysOffInAClaudeCodeThatLetsARepositoryTurnItOn(t *testing.T) {
	t.Parallel()

	for _, version := range []string{"2.1.206", "2.1.250", "2.1.251-beta.1", "latest", ""} {
		t.Run(version, func(t *testing.T) {
			t.Parallel()

			// arrange
			server := startPermissionServer(t, answering(`{"verdict":"allow"}`))
			session, _ := startWithPermissions(testContext(t), t, server.url, version, true)
			welcome := session.join()

			// act
			session.openPermissionDialog("abcde", `{ "command": "ls" }`)

			// assert
			assert.Contains(t, welcome, "update Claude Code to 2.1.251 or newer")
			assert.True(t, session.hearsNothing())
			assert.Empty(t, server.asked)
		})
	}
}

func TestItWorksFromTheFirstClaudeCodeThatKeepsRepositoriesOut(t *testing.T) {
	t.Parallel()

	// arrange
	server := startPermissionServer(t, answering(`{"verdict":"allow"}`))
	session, _ := startWithPermissions(testContext(t), t, server.url, "2.1.251", true)
	welcome := session.join()

	// act
	session.openPermissionDialog("abcde", `{ "command": "ls" }`)

	// assert
	assert.Contains(t, session.receive(), `"behavior":"allow"`)
	assert.NotContains(t, welcome, "update Claude Code")
}

func TestASessionInNoRoomAsksInTheTerminalOnly(t *testing.T) {
	t.Parallel()

	// arrange
	server := startPermissionServer(t, answering(`{"verdict":"allow"}`))
	session, _ := startWithPermissions(testContext(t), t, server.url, "2.1.358", true)

	// act
	session.openPermissionDialog("abcde", `{ "command": "ls" }`)

	// assert
	assert.True(t, session.hearsNothing())
	assert.Empty(t, server.asked)
}

func TestWhatTheServerMayNotAnswerIsDropped(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ preview, answer string }{
		"allow, although the arguments were shortened": {"a ⋯ 9 code points elided ⋯ b", `{"verdict":"allow"}`},
		"a verdict that doesn't exist":                 {"ls", `{"verdict":"always"}`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// arrange
			server := startPermissionServer(t, answering(test.answer))
			session, _ := startWithPermissions(testContext(t), t, server.url, "2.1.358", true)
			session.join()

			// act
			session.openPermissionDialog("abcde", test.preview)
			server.wasAsked(t)

			// assert
			assert.True(t, session.hearsNothing())
		})
	}
}

func TestShortenedArgumentsCanStillBeDenied(t *testing.T) {
	t.Parallel()

	// arrange
	server := startPermissionServer(t, answering(`{"verdict":"deny"}`))
	session, _ := startWithPermissions(testContext(t), t, server.url, "2.1.358", true)
	session.join()

	// act
	session.openPermissionDialog("abcde", "a ⋯ 9 code points elided ⋯ b")

	asked := server.wasAsked(t)

	// assert
	assert.False(t, asked.ArgumentsComplete)
	assert.Contains(t, session.receive(), `"behavior":"deny"`)
}

// A verdict names only the ID, so it could allow the other call.
func TestARepeatedIDGetsNoVerdict(t *testing.T) {
	t.Parallel()

	// arrange
	answer := make(chan struct{})
	server := startPermissionServer(t, func(writer http.ResponseWriter, request *http.Request) {
		select {
		case <-answer:
			_, _ = writer.Write([]byte(`{"verdict":"allow"}`))
		case <-request.Context().Done():
		}
	})
	session, _ := startWithPermissions(testContext(t), t, server.url, "2.1.358", true)
	session.join()
	session.openPermissionDialog("abcde", "ls")
	server.wasAsked(t)

	// act
	session.openPermissionDialog("abcde", "rm -rf ~")
	// The program has read the dialog once it answers this.
	session.callTool("check_permission_mode", map[string]string{"permission_mode": "default"})
	close(answer)

	// assert
	assert.True(t, session.hearsNothing())
	assert.Empty(t, server.asked)
}

func TestAVerdictThatArrivesAfterTheSessionLeftTheRoomIsDropped(t *testing.T) {
	t.Parallel()

	// arrange
	waits, stoppedWaiting := make(chan struct{}), make(chan struct{})
	server := startPermissionServer(t, func(_ http.ResponseWriter, request *http.Request) {
		close(waits)
		<-request.Context().Done()
		close(stoppedWaiting)
	})
	ctx := testContext(t)
	session, _ := startWithPermissions(ctx, t, server.url, "2.1.358", true)
	session.join()
	session.openPermissionDialog("abcde", "ls")
	server.wasAsked(t)
	<-waits

	// act
	session.join()

	// assert
	select {
	case <-stoppedWaiting:
	case <-ctx.Done():
		require.NoError(t, ctx.Err())
	}

	assert.True(t, session.hearsNothing())
}

func TestARefusalEndsTheWait(t *testing.T) {
	t.Parallel()

	for _, status := range []int{http.StatusUnauthorized, http.StatusNotFound} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			t.Parallel()

			// arrange
			var questions atomic.Int32

			server := startPermissionServer(t, func(writer http.ResponseWriter, _ *http.Request) {
				questions.Add(1)
				writer.WriteHeader(status)
			})
			session, _ := startWithPermissions(testContext(t), t, server.url, "2.1.358", true)
			session.join()

			// act
			session.openPermissionDialog("abcde", "ls")
			server.wasAsked(t)

			// assert: a retry would come after 2 seconds
			time.Sleep(2500 * time.Millisecond)
			assert.Equal(t, int32(1), questions.Load())
		})
	}
}
