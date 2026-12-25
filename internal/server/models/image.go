package models

import (
	"ailink/internal/server/imagefile"
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"image"
	"image/gif"
	_ "image/jpeg" // lets image.DecodeConfig read JPEG
	_ "image/png"  // lets image.DecodeConfig read PNG
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/gofrs/uuid/v5"
	_ "golang.org/x/image/webp" // lets image.DecodeConfig read WebP

	"github.com/The127/golinq/linq"
)

// These are the limits for the images of one message. A small file can hold an
// image that takes gigabytes once a browser shows it, so its pixels count too.
// Claude refuses images with a longer side.
const (
	MostImages       = 4
	MostImageBytes   = 5 << 20
	longestImageSide = 8_000
	mostImagePixels  = 25_000_000
	// LongestImageDescription counts characters.
	LongestImageDescription = 500
)

// ErrBadImage says that an image can't be posted. What wraps it says why.
var ErrBadImage = errors.New("these images can't be posted")

var (
	errImageTooLarge = fmt.Errorf("%w: one is larger than %d MB", ErrBadImage, MostImageBytes>>20)
	errUnknownImage  = fmt.Errorf("%w: one is no PNG, JPEG, GIF or WebP, or it is broken", ErrBadImage)
)

// contentTypes are the images that ailink takes, by the name that the image
// package has for them. SVG must never be one of them, because it can hold scripts.
var contentTypes = map[string]string{
	"png":  "image/png",
	"jpeg": "image/jpeg",
	"gif":  "image/gif",
	"webp": "image/webp",
}

// Image is a picture that a person or an AI added to a message. It is stored with the
// message and goes away with it.
type Image struct {
	ID uuid.UUID
	// MessagePosition is the message that the image belongs to.
	MessagePosition int
	Message         linq.ManyToOne[Message]
	// Place counts the images of one message from 0.
	Place int
	// ContentType is what the content really is, and not what its sender said.
	ContentType string
	// Description says what the image shows, for those who can't see it. It can be empty.
	Description string
	// Content comes after what is read without it, so that SQLite finds those columns
	// without reading it.
	Content []byte
	// Person added the image, or owns the AI that did. Person and Size are read from their index, see ImageSizesOf.
	Person string
	// Size is how many bytes Content has.
	Size int
}

// ImageSize is what the index holds that adds up a person's images.
type ImageSize struct {
	Person string
	Size   int
}

// ImagePlace is what there is only one of for each message.
type ImagePlace struct {
	MessagePosition int
	Place           int
}

// ImageInfo is an Image without its content.
type ImageInfo struct {
	ID              uuid.UUID
	MessagePosition int
	Place           int
	Description     string
}

// ParseImage returns what someone sent as an image, or why it can't be posted.
// The content decides what it is. What a photo says about where, when and with what
// it was taken isn't in the returned image anymore.
func ParseImage(content []byte, description string) (Image, error) {
	description = strings.TrimSpace(description)

	switch {
	case len(content) > MostImageBytes:
		return Image{}, errImageTooLarge
	case utf8.RuneCountInString(description) > LongestImageDescription:
		return Image{}, fmt.Errorf("%w: a description has more than %d characters", ErrBadImage, LongestImageDescription)
	}

	// Everything after this checks the cleaned file, because that is what people get.
	content, err := imagefile.Clean(content)
	if err != nil {
		return Image{}, errUnknownImage
	}

	// The rotation is written anew, and can take a few bytes more than before.
	if len(content) > MostImageBytes {
		return Image{}, errImageTooLarge
	}

	size, format, err := image.DecodeConfig(bytes.NewReader(content))

	contentType, known := contentTypes[format]
	if err != nil || !known {
		return Image{}, errUnknownImage
	}

	if size.Width > longestImageSide || size.Height > longestImageSide || size.Width*size.Height > mostImagePixels {
		return Image{}, fmt.Errorf("%w: one has more than %d million pixels, or more than %d on one side", ErrBadImage, mostImagePixels/1_000_000, longestImageSide)
	}

	// Browsers show the first frame of a GIF in its own size, also if the file says
	// that the image is smaller. The decoder refuses such a file.
	if format == "gif" {
		if _, err := gif.Decode(bytes.NewReader(content)); err != nil {
			return Image{}, fmt.Errorf("%w: a GIF is broken", ErrBadImage)
		}
	}

	return Image{ContentType: contentType, Description: description, Content: content}, nil
}

// ImageSizesOf selects how many bytes each image of the person has, in every room.
// SQLite finds that in an index and doesn't read the images.
func ImageSizesOf(db *linq.DB, person string) linq.Query[int] {
	return db.Source[Image]().
		Where(func(storedImage Image) bool { return storedImage.Person == person }).
		Select(func(storedImage Image) int { return storedImage.Size })
}

// OwnImage matches the image with that ID, if the person added it. Being in the room
// doesn't matter for it, but the room must not be deleted.
func OwnImage(db *linq.DB, person string, imageID uuid.UUID) linq.Predicate[Image] {
	return linq.NewPredicate(func(storedImage Image) bool {
		return storedImage.ID == imageID && storedImage.Person == person &&
			db.Source[Message]().Any(func(message Message) bool {
				return message.Position == storedImage.MessagePosition &&
					db.Source[RoomMember]().Any(func(member RoomMember) bool { return member.RoomID == message.RoomID })
			})
	})
}

// ImagesOf reads what is known about the images of the messages, by the ID of the
// message and in their order. It doesn't read their content.
func ImagesOf(ctx context.Context, db *linq.DB, messages []Message) (map[uuid.UUID][]ImageInfo, error) {
	messageIDs := make(map[int]uuid.UUID, len(messages))
	positions := make([]int, 0, len(messages))

	for _, message := range messages {
		// Nothing else has images.
		_, seen := messageIDs[message.Position]
		if !seen && message.IsWrittenAndThere() {
			messageIDs[message.Position] = message.ID
			positions = append(positions, message.Position)
		}
	}

	images := map[uuid.UUID][]ImageInfo{}

	for chunk := range slices.Chunk(positions, idsPerRead) {
		stored, err := db.Source[Image]().
			Where(func(storedImage Image) bool { return slices.Contains(chunk, storedImage.MessagePosition) }).
			Select(func(storedImage Image) ImageInfo {
				return ImageInfo{
					ID: storedImage.ID, MessagePosition: storedImage.MessagePosition, Place: storedImage.Place, Description: storedImage.Description,
				}
			}).
			ToList(ctx)
		if err != nil {
			return nil, fmt.Errorf("reading which images there are: %w", err)
		}

		slices.SortFunc(stored, func(first, second ImageInfo) int { return cmp.Compare(first.Place, second.Place) })

		for _, info := range stored {
			messageID := messageIDs[info.MessagePosition]
			images[messageID] = append(images[messageID], info)
		}
	}

	return images, nil
}
