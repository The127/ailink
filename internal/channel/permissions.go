package channel

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Only a hook learns the permission mode, so the plugin's hooks pass it to the
// channel. See plugin/hooks/hooks.json.
type permissionModeInput struct {
	Event string `json:"hook_event_name,omitempty"`
	Mode  string `json:"permission_mode,omitempty"`
}

const unseenMode = "\n\nTell your user this warning: ailink can't see this session's permission mode, " +
	"so it won't warn them when the session can act without asking. Hooks may be turned off."

// modeNames are the modes in which Claude Code can act without asking. In plan
// mode it can, because auto mode reviews the commands there by default.
var modeNames = map[string]string{
	"acceptEdits":       "accept edits mode",
	"auto":              "auto mode",
	"bypassPermissions": "bypass permissions mode",
	"plan":              "plan mode",
}

// permissionWarning is empty for a mode that asks or refuses.
func permissionWarning(mode string) string {
	if mode == "default" || mode == "dontAsk" {
		return ""
	}

	problem := "ailink doesn't know this session's permission mode, so it may act without asking you."
	if name, known := modeNames[mode]; known {
		problem = fmt.Sprintf("this session is in %s, where Claude Code can act without asking you.", name)
	}

	return problem + " A message from the room can then change things on your machine. " +
		"Press Shift+Tab until Claude Code shows manual mode."
}

// checkPermissionMode answers a hook. Claude Code shows the user what it
// returns as systemMessage.
func (roomSession *session) checkPermissionMode(_ context.Context, _ *mcp.CallToolRequest, input permissionModeInput) (*mcp.CallToolResult, any, error) {
	roomSession.mutex.Lock()
	roomSession.modeSeen = true
	inRoom := roomSession.room != nil
	roomSession.mutex.Unlock()

	// A session that is in no room has nothing to fear from one. The hook before
	// join_room is the exception, as the session is about to be in one.
	warning := permissionWarning(input.Mode)
	if warning == "" || (input.Event == "UserPromptSubmit" && !inRoom) {
		return textResult("{}"), nil, nil
	}

	// Strings always encode.
	output, _ := json.Marshal(map[string]string{"systemMessage": "ailink: " + warning})

	return textResult(string(output)), nil, nil
}
