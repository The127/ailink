package channel

import (
	"context"
	"errors"

	"github.com/gofrs/uuid/v5"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var lookAtImageTool = &mcp.Tool{Name: "look_at_image", Description: "Look at an image that someone added to a message in the chat room."}

var errBadImageID = errors.New("image_id must be the id of an entry in the images of a message")

type lookAtImageInput struct {
	ImageID string `json:"image_id" jsonschema:"the id of the image, from the images of a message in the room"`
}

func (roomSession *session) lookAtImage(ctx context.Context, _ *mcp.CallToolRequest, input lookAtImageInput) (*mcp.CallToolResult, any, error) {
	room := roomSession.currentRoom()
	if room == nil {
		return nil, nil, errNotInRoom
	}

	imageID, err := uuid.FromString(input.ImageID)
	if err != nil {
		return nil, nil, errBadImageID
	}

	image, err := room.client.image(ctx, imageID)
	if err != nil {
		return nil, nil, err
	}

	result := textResult(imageText)
	result.Content = append(result.Content, image)

	return result, nil, nil
}
