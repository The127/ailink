package channel

import (
	"context"
	"encoding/json"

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

// checkPermissionMode answers a hook. Claude Code shows the user what it
// returns as systemMessage.
func (roomSession *session) checkPermissionMode(_ context.Context, _ *mcp.CallToolRequest, input checkPermissionModeInput) (*mcp.CallToolResult, any, error) {
	roomSession.rememberModeSeen()

	inRoom := roomSession.currentRoom() != nil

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
