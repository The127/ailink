package channel

import (
	"context"
	"errors"

	"github.com/gofrs/uuid/v5"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var readEarlierMessagesTool = &mcp.Tool{
	Name:        "read_earlier_messages",
	Description: "Read what was said in the chat room before the messages you got when you joined, one part at a time.",
}

var errBadBefore = errors.New("before must be the ID from the last answer of this tool. Leave it out to start again")

// The session passes on where to go on, instead of ailink remembering it. No
// part is skipped then when an answer gets lost or two calls run at once, and the
// session can read a part again that it has forgotten.
type readEarlierMessagesInput struct {
	Before string `json:"before,omitempty" jsonschema:"where to go on, from the last answer of this tool. Leave it out the first time"`
}

func (roomSession *session) readEarlierMessages(ctx context.Context, _ *mcp.CallToolRequest, input readEarlierMessagesInput) (*mcp.CallToolResult, any, error) {
	room := roomSession.currentRoom()
	if room == nil {
		return nil, nil, errNotInRoom
	}

	before := room.joined.FirstMessageID

	if input.Before != "" {
		var err error
		if before, err = uuid.FromString(input.Before); err != nil {
			return nil, nil, errBadBefore
		}
	}

	earlier, err := room.client.earlierMessages(ctx, before)
	if err != nil {
		return nil, nil, err
	}

	return textResult(earlierText(earlier, room.joined)), nil, nil
}
