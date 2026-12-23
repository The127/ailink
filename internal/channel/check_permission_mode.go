package channel

import (
	"context"
	"encoding/json"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var checkPermissionModeTool = &mcp.Tool{
	Name:        "check_permission_mode",
	Description: "ailink's hooks call this to warn your user. Don't call it yourself.",
}

// Only a hook learns the permission mode, so the plugin's hooks pass it to the
// channel. See plugin/hooks/hooks.json.
type checkPermissionModeInput struct {
	Event string `json:"hook_event_name,omitempty"`
	Mode  string `json:"permission_mode,omitempty"`
}

// settingsTimeout is short, because Claude Code holds back the user's prompt
// until the hook has its answer.
const settingsTimeout = 2 * time.Second

// checkPermissionMode answers a hook. Claude Code shows the user what it
// returns as systemMessage.
func (roomSession *session) checkPermissionMode(ctx context.Context, _ *mcp.CallToolRequest, input checkPermissionModeInput) (*mcp.CallToolResult, any, error) {
	roomSession.rememberModeSeen()

	warning := permissionWarning(input.Mode)
	if warning == "" || !roomSession.warnsOn(input) || (input.Mode == autoMode && roomSession.ownerHidAutoModeWarning(ctx)) {
		return textResult("{}"), nil, nil
	}

	// Strings always encode.
	output, _ := json.Marshal(map[string]string{"systemMessage": "ailink: " + warning})

	return textResult(string(output)), nil, nil
}

// warnsOn says whether the hook is the one to warn from. Joining has a hook
// before and after it. The one before warns in time, but the session doesn't know
// its owner then, so auto mode, whose warning the owner can hide, has to wait for
// the one after.
func (roomSession *session) warnsOn(input checkPermissionModeInput) bool {
	switch input.Event {
	case "PreToolUse":
		return input.Mode != autoMode
	case "PostToolUse":
		return input.Mode == autoMode
	case "UserPromptSubmit":
		// A session that is in no room has nothing to fear from one.
		return roomSession.currentRoom() != nil
	default:
		return true
	}
}

// ownerHidAutoModeWarning is only true if the server says so in time. Whatever
// goes wrong, the owner is warned.
func (roomSession *session) ownerHidAutoModeWarning(ctx context.Context) bool {
	room := roomSession.currentRoom()
	if room == nil {
		return false
	}

	ctx, cancel := context.WithTimeout(ctx, settingsTimeout)
	defer cancel()

	settings, err := room.client.ownerSettings(ctx)

	return err == nil && settings.AutoModeWarningHidden
}
