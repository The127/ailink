package channel_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// startRoom starts a session and a server that lets it join with any code.
func startRoom(t *testing.T) claudeCode {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/api/join" {
			_, _ = writer.Write([]byte(`{"name":"karo/api","owner":"karo","token":"t"}`))
			return
		}

		<-request.Context().Done()
	}))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	t.Cleanup(cancel)

	return startSession(ctx, t, server.URL)
}

func (claude claudeCode) hook(event, mode string) string {
	return claude.callTool("check_permission_mode", map[string]string{"hook_event_name": event, "permission_mode": mode})
}

func (claude claudeCode) join() string {
	return claude.callTool("join_room", map[string]string{"code": "ABCD-EFGH"})
}

func TestTheOwnerIsWarnedOnJoiningInAModeThatDoesNotAsk(t *testing.T) {
	t.Parallel()

	for mode, name := range map[string]string{
		"auto":              "auto mode",
		"bypassPermissions": "bypass permissions mode",
		"acceptEdits":       "accept edits mode",
		"plan":              "plan mode",
	} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()

			// arrange
			session := startRoom(t)

			// act
			reply := session.hook("PreToolUse", mode)

			// assert
			assert.Contains(t, reply, "systemMessage")
			assert.Contains(t, reply, "this session is in "+name)
		})
	}
}

func TestNothingIsSaidInAModeThatAsksOrRefuses(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"default", "dontAsk"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()

			// arrange
			session := startRoom(t)

			// act
			reply := session.hook("PreToolUse", mode)

			// assert
			assert.Contains(t, reply, `"text":"{}"`)
		})
	}
}

func TestAModeThatAilinkDoesNotKnowIsNotTakenForASafeOne(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"", "yolo"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()

			// arrange
			session := startRoom(t)

			// act
			reply := session.hook("PreToolUse", mode)

			// assert
			assert.Contains(t, reply, "ailink doesn't know this session's permission mode")
		})
	}
}

func TestASessionThatIsInNoRoomIsNotWarnedAboutItsPrompts(t *testing.T) {
	t.Parallel()

	// arrange
	session := startRoom(t)

	// act
	reply := session.hook("UserPromptSubmit", "auto")

	// assert
	assert.Contains(t, reply, `"text":"{}"`)
}

func TestASessionInARoomIsWarnedAboutItsPrompts(t *testing.T) {
	t.Parallel()

	// arrange: a message from the room is a prompt too
	session := startRoom(t)
	session.join()

	// act
	reply := session.hook("UserPromptSubmit", "auto")

	// assert
	assert.Contains(t, reply, "this session is in auto mode")
}

func TestJoiningSaysSoWhenNoHookReportedThePermissionMode(t *testing.T) {
	t.Parallel()

	// arrange: hooks are turned off
	session := startRoom(t)

	// act
	reply := session.join()

	// assert
	assert.Contains(t, reply, "ailink can't see this session's permission mode")
}

func TestJoiningSaysNothingAboutHooksThatReported(t *testing.T) {
	t.Parallel()

	// arrange
	session := startRoom(t)
	session.hook("PreToolUse", "default")

	// act
	reply := session.join()

	// assert
	assert.NotContains(t, reply, "permission mode")
}

func TestThePluginsHooksAskTheChannel(t *testing.T) {
	t.Parallel()

	// arrange
	data, err := os.ReadFile("../../plugin/hooks/hooks.json")
	require.NoError(t, err)

	var plugin struct {
		Hooks map[string][]struct {
			Matcher string
			Hooks   []struct {
				Type, Server, Tool string
				Input              map[string]string
			}
		}
	}
	require.NoError(t, json.Unmarshal(data, &plugin))
	require.Contains(t, plugin.Hooks, "UserPromptSubmit")
	require.Contains(t, plugin.Hooks, "PreToolUse")
	assert.Equal(t, "mcp__plugin_ailink_ailink__join_room", plugin.Hooks["PreToolUse"][0].Matcher)

	for event, groups := range plugin.Hooks {
		hook := groups[0].Hooks[0]
		session := startRoom(t)
		session.join()

		input := map[string]string{}
		for name, value := range hook.Input {
			input[name] = strings.NewReplacer("${hook_event_name}", event, "${permission_mode}", "auto").Replace(value)
		}

		// act
		reply := session.callTool(hook.Tool, input)

		// assert
		assert.Equal(t, "mcp_tool", hook.Type)
		assert.Equal(t, "plugin:ailink:ailink", hook.Server)
		assert.Contains(t, reply, "this session is in auto mode", event)
	}
}
