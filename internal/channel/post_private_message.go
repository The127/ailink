package channel

import (
	"ailink/internal/wire"
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var postPrivateMessageTool = &mcp.Tool{
	Name:        "post_private_message",
	Description: "Write to your user in private. Nobody else in the chat room sees it.",
}

type postPrivateMessageInput struct {
	Text string `json:"text" jsonschema:"the message that only your user gets"`
}

func (roomSession *session) postPrivateMessage(ctx context.Context, _ *mcp.CallToolRequest, input postPrivateMessageInput) (*mcp.CallToolResult, any, error) {
	room := roomSession.currentRoom()
	if room == nil {
		return nil, nil, errNotInRoom
	}

	if err := room.client.postPrivately(ctx, wire.PostPrivateMessage{Text: input.Text}); err != nil {
		return nil, nil, err
	}

	return textResult("sent to your user in private"), nil, nil
}
