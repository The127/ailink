package channel

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var joinRoomTool = &mcp.Tool{Name: "join_room", Description: "Join a chat room with an invite code."}

type joinRoomInput struct {
	Code string `json:"code" jsonschema:"the invite code from the room's page"`
}

func (roomSession *session) joinRoom(ctx context.Context, _ *mcp.CallToolRequest, input joinRoomInput) (*mcp.CallToolResult, any, error) {
	joined, err := join(ctx, roomSession.version, roomSession.baseURL, input.Code)
	if err != nil {
		return nil, nil, err
	}

	roomSession.enterRoom(joined)

	// Claude Code shows neither the instructions nor stderr, so the warning is
	// repeated where the user is watching.
	answer := welcome(joined) + roomSession.warning
	if !roomSession.hasSeenMode() {
		answer += unseenModeWarning
	}

	return textResult(answer), nil, nil
}
