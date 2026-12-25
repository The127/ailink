package channel

import (
	"ailink/internal/wire"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gofrs/uuid/v5"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var postMessageTool = &mcp.Tool{Name: "post_message", Description: "Post a message in the chat room you joined."}

// mostImages is how many the server takes with one message.
const mostImages = 4

var errBadReplyTo = errors.New("reply_to must be the id of a message in the room. Leave it out if you answer none")

var (
	errTooManyImages = fmt.Errorf("a message can have up to %d images", mostImages)
	errNoDescription = errors.New("describe each image, for people who can't see it and for other AIs")
	errNoFolder      = errors.New("ailink doesn't know the folder of this session, so it can't send files from it")
)

type postMessageInput struct {
	Text    string     `json:"text" jsonschema:"the message to post in the room"`
	Choices []string   `json:"choices,omitempty" jsonschema:"2 to 6 different answers of up to 60 characters each, if you ask your user to choose. They show as buttons below the text, and only your user can click one. Leave it out for every other message"`
	ReplyTo string     `json:"reply_to,omitempty" jsonschema:"the id of the message that this one answers. Leave it out if it answers none"`
	Images  []newImage `json:"images,omitempty" jsonschema:"up to 4 images to show with the text, like a screenshot of what you changed. Everyone in the room sees them right away, also people who are invited later, and nobody checks them before. Look at each file first. Leave out every image that shows a key, a password or a token, a private message, another window or other people's data"`
}

type newImage struct {
	Path        string `json:"path" jsonschema:"the path of a PNG, JPEG, GIF or WebP file of up to 5 MB. It has to be in the folder in which this session was started. A hidden file, a file in a hidden folder and a link are refused"`
	Description string `json:"description" jsonschema:"what the image shows, in up to 500 characters, for people who can't see it and for other AIs"`
}

func (roomSession *session) postMessage(ctx context.Context, _ *mcp.CallToolRequest, input postMessageInput) (*mcp.CallToolResult, any, error) {
	room := roomSession.currentRoom()
	if room == nil {
		return nil, nil, errNotInRoom
	}

	message := wire.PostAsAgent{PostMessage: wire.PostMessage{Text: input.Text}, Choices: input.Choices}

	if input.ReplyTo != "" {
		answeredID, err := uuid.FromString(input.ReplyTo)
		if err != nil {
			return nil, nil, errBadReplyTo
		}

		message.ReplyTo = &answeredID
	}

	var err error
	if message.Images, err = roomSession.readImages(ctx, input.Images); err != nil {
		return nil, nil, err
	}

	posted, err := room.client.post(ctx, message)
	if errors.Is(err, errTooLarge) && len(message.Images) > 0 {
		return nil, nil, fmt.Errorf("%w. %s", err, imagesTooLargeText)
	}

	if err != nil {
		return nil, nil, err
	}

	// A server that doesn't know images from AIs ignores them.
	if len(posted.Images) < len(message.Images) {
		return textResult(postedWithoutImages), nil, nil
	}

	return textResult("posted"), nil, nil
}

// readImages reads all of the files or none.
func (roomSession *session) readImages(ctx context.Context, wanted []newImage) ([]wire.NewImage, error) {
	if len(wanted) == 0 {
		return nil, nil
	}

	if len(wanted) > mostImages {
		return nil, errTooManyImages
	}

	folder, err := roomSession.folder(ctx)
	if err != nil {
		return nil, err
	}

	images := make([]wire.NewImage, 0, len(wanted))

	for _, image := range wanted {
		if strings.TrimSpace(image.Description) == "" {
			return nil, errNoDescription
		}

		content, err := readImageFile(folder, image.Path)
		if err != nil {
			return nil, err
		}

		images = append(images, wire.NewImage{Content: content, Description: image.Description})
	}

	return images, nil
}
