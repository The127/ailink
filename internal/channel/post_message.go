package channel

import (
	"ailink/internal/wire"
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var postMessageTool = &mcp.Tool{Name: "post_message", Description: "Post a message in the chat room you joined."}

type postMessageInput struct {
	Text    string   `json:"text" jsonschema:"the message to post in the room"`
	Choices []string `json:"choices,omitempty" jsonschema:"2 to 6 different answers of up to 60 characters each, if you ask your user to choose. They show as buttons below the text, and only your user can click one. Leave it out for every other message"`
}

func (roomSession *session) postMessage(ctx context.Context, _ *mcp.CallToolRequest, input postMessageInput) (*mcp.CallToolResult, any, error) {
	room := roomSession.currentRoom()
	if room == nil {
		return nil, nil, errNotInRoom
	}

	message := wire.PostAsAgent{PostMessage: wire.PostMessage{Text: input.Text}, Choices: input.Choices}
	if err := room.client.post(ctx, message); err != nil {
		return nil, nil, err
	}

	return textResult("posted"), nil, nil
}
