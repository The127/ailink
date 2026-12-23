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

const (
	warningShown  = `{"autoModeWarningHidden":false}`
	warningHidden = `{"autoModeWarningHidden":true}`
)

// startRoom starts a session whose owner is warned about auto mode, and a server
// that lets it join with any code.
func startRoom(t *testing.T) claudeCode {
	t.Helper()

	return startRoomWithSettings(t, func(writer http.ResponseWriter, _ *http.Request) { _, _ = writer.Write([]byte(warningShown)) })
}

// startRoomWithSettings answers the session's request for its owner's settings
// with answerSettings.
func startRoomWithSettings(t *testing.T, answerSettings http.HandlerFunc) claudeCode {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/api/join" {
			_, _ = writer.Write([]byte(`{"name":"karo/api","owner":"karo","token":"t"}`))
			return
		}

		if request.URL.Path == "/api/agent/settings" {
			answerSettings(writer, request)
			return
		}

		<-request.Context().Done()
	}))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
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

func TestTheWarningAboutAutoModeComesRightAfterJoining(t *testing.T) {
	t.Parallel()

	// arrange
	session := startRoom(t)

	// act
	before := session.hook("PreToolUse", "auto")
	session.join()
	after := session.hook("PostToolUse", "auto")

	// assert
	assert.Contains(t, before, `"text":"{}"`)
	assert.Contains(t, after, "systemMessage")
	assert.Contains(t, after, "this session is in auto mode")
}

func TestAWarningThatCameBeforeJoiningIsNotRepeatedAfterIt(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"bypassPermissions", "acceptEdits", "plan", "yolo", "default"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()

			// arrange
			session := startRoom(t)
			session.hook("PreToolUse", mode)
			session.join()

			// act
			reply := session.hook("PostToolUse", mode)

			// assert
			assert.Contains(t, reply, `"text":"{}"`)
		})
	}
}

func TestAnOwnerWhoHidTheWarningIsNotWarnedAboutAutoMode(t *testing.T) {
	t.Parallel()

	for _, event := range []string{"PostToolUse", "UserPromptSubmit"} {
		t.Run(event, func(t *testing.T) {
			t.Parallel()

			// arrange
			session := startRoomWithSettings(t, func(writer http.ResponseWriter, request *http.Request) {
				if request.Header.Get("Authorization") != "Bearer t" {
					writer.WriteHeader(http.StatusUnauthorized)
				}

				_, _ = writer.Write([]byte(warningHidden))
			})
			session.join()

			// act
			reply := session.hook(event, "auto")

			// assert
			assert.Contains(t, reply, `"text":"{}"`)
		})
	}
}

func TestAnOwnerWhoHidTheWarningIsStillWarnedAboutOtherModes(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"bypassPermissions", "acceptEdits", "plan", "", "yolo"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()

			// arrange
			session := startRoomWithSettings(t, func(writer http.ResponseWriter, _ *http.Request) { _, _ = writer.Write([]byte(warningHidden)) })
			before := session.hook("PreToolUse", mode)
			session.join()

			// act
			reply := session.hook("UserPromptSubmit", mode)

			// assert
			assert.Contains(t, before, "systemMessage")
			assert.Contains(t, reply, "systemMessage")
		})
	}
}

func TestAChangedChoiceCountsForTheNextPrompt(t *testing.T) {
	t.Parallel()

	// arrange
	answers := make(chan string, 2)
	answers <- warningHidden

	answers <- warningShown

	session := startRoomWithSettings(t, func(writer http.ResponseWriter, _ *http.Request) { _, _ = writer.Write([]byte(<-answers)) })
	session.join()

	// act
	first := session.hook("UserPromptSubmit", "auto")
	second := session.hook("UserPromptSubmit", "auto")

	// assert
	assert.Contains(t, first, `"text":"{}"`)
	assert.Contains(t, second, "this session is in auto mode")
}

func TestTheOwnerIsWarnedWhenTheServerDoesNotSayThatTheyHidTheWarning(t *testing.T) {
	t.Parallel()

	answering := func(status int, body string) http.HandlerFunc {
		return func(writer http.ResponseWriter, _ *http.Request) {
			writer.WriteHeader(status)
			_, _ = writer.Write([]byte(body))
		}
	}

	for name, answerSettings := range map[string]http.HandlerFunc{
		"a server that is too old": http.NotFound,
		"a server that failed":     answering(http.StatusInternalServerError, warningHidden),
		"a refused token":          answering(http.StatusUnauthorized, warningHidden),
		"a redirect": func(writer http.ResponseWriter, request *http.Request) {
			http.Redirect(writer, request, "/elsewhere", http.StatusFound)
		},
		"a page of a proxy":     answering(http.StatusOK, "<html>Log in</html>"),
		"no body":               answering(http.StatusOK, ""),
		"null":                  answering(http.StatusOK, "null"),
		"nothing about it":      answering(http.StatusOK, "{}"),
		"another type":          answering(http.StatusOK, `{"autoModeWarningHidden":"true"}`),
		"an answer cut short":   answering(http.StatusOK, `{"autoModeWarningHidden":true`),
		"a lost connection":     func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) },
		"a server that is slow": func(_ http.ResponseWriter, request *http.Request) { <-request.Context().Done() },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// arrange
			session := startRoomWithSettings(t, answerSettings)
			session.join()

			// act: a slow server must not hold up the prompt until the session's time runs out
			reply := session.hook("UserPromptSubmit", "auto")

			// assert
			assert.Contains(t, reply, "this session is in auto mode")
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

	for _, event := range []string{"PreToolUse", "PostToolUse"} {
		require.Contains(t, plugin.Hooks, event)
		assert.Equal(t, "mcp__plugin_ailink_ailink__join_room", plugin.Hooks[event][0].Matcher)
	}

	// Before joining, nobody can know yet whether the owner hid the warning about auto mode.
	modes := map[string]string{"PreToolUse": "plan", "PostToolUse": "auto", "UserPromptSubmit": "auto"}

	for event, groups := range plugin.Hooks {
		hook := groups[0].Hooks[0]
		session := startRoom(t)
		session.join()

		input := map[string]string{}
		for name, value := range hook.Input {
			input[name] = strings.NewReplacer("${hook_event_name}", event, "${permission_mode}", modes[event]).Replace(value)
		}

		// act
		reply := session.callTool(hook.Tool, input)

		// assert
		assert.Equal(t, "mcp_tool", hook.Type)
		assert.Equal(t, "plugin:ailink:ailink", hook.Server)
		assert.Contains(t, reply, "this session is in "+modes[event]+" mode", event)
	}
}
