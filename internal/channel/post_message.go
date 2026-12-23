package channel

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var postMessageTool = &mcp.Tool{Name: "post_message", Description: "Post a message in the chat room you joined."}

type postMessageInput struct {
	Text string `json:"text" jsonschema:"the message to post in the room"`
}

func (roomSession *session) postMessage(ctx context.Context, _ *mcp.CallToolRequest, input postMessageInput) (*mcp.CallToolResult, any, error) {
	room := roomSession.currentRoom()
	if room == nil {
		return nil, nil, errNotInRoom
	}

	if err := room.client.post(ctx, input.Text); err != nil {
		return nil, nil, err
	}

	return textResult("posted"), nil, nil
}
