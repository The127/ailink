package queries

import (
	"ailink/internal/server/models"
	"context"
	"fmt"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// mostOwnImages is how many images ListOwnImages returns.
const mostOwnImages = 100

// ListOwnImages asks for the largest images that the person and their AIs added to
// messages, in every room, also in those that they left.
type ListOwnImages struct {
	Person string
}

// ListOwnImagesResult holds the images, the largest first.
type ListOwnImagesResult struct {
	Images []OwnImage
	// HasMore says that there are smaller ones that aren't in Images.
	HasMore bool
	// UsedBytes is what all images of the person take, also those that aren't in Images.
	UsedBytes int
	// SpaceBytes is how much they can take.
	SpaceBytes int
}

// OwnImage is an image without its content, for who added it. It may be in a room
// that they left, so it has nothing else of that room or of the message.
type OwnImage struct {
	ID          uuid.UUID
	Description string
	Size        int
	SentAt      time.Time
	// RoomName is nil if the person isn't in the room.
	RoomName *string
}

// ListOwnImagesHandler handles ListOwnImages.
type ListOwnImagesHandler struct {
	db         *linq.DB
	imageSpace int
}

// NewListOwnImagesHandler returns the handler. imageSpace is how many bytes all images
// of one person can have together.
func NewListOwnImagesHandler(db *linq.DB, imageSpace int) *ListOwnImagesHandler {
	return &ListOwnImagesHandler{db: db, imageSpace: imageSpace}
}

// Handle reads everything in one transaction, so that the sum fits the images, and a
// room is only named if the person was in it when its image was read.
func (handler *ListOwnImagesHandler) Handle(ctx context.Context, query ListOwnImages) (ListOwnImagesResult, error) {
	result := ListOwnImagesResult{SpaceBytes: handler.imageSpace}

	err := handler.db.Transaction(ctx, func(ctx context.Context, transaction *linq.DB) error {
		var err error

		result.UsedBytes, err = models.ImageSizesOf(transaction, query.Person).SumOf(ctx, func(size int) int { return size })
		if err != nil {
			return fmt.Errorf("adding up the person's images: %w", err)
		}

		largest, err := largestImagesOf(transaction, query.Person, mostOwnImages+1).ToList(ctx)
		if err != nil {
			return fmt.Errorf("listing the person's images: %w", err)
		}

		result.HasMore = len(largest) > mostOwnImages
		largest = largest[:min(len(largest), mostOwnImages)]

		roomNames, err := roomNamesOf(ctx, transaction, query.Person)
		if err != nil {
			return err
		}

		result.Images = make([]OwnImage, 0, len(largest))

		for _, image := range largest {
			ownImage := OwnImage{ID: image.ID, Description: image.Description, Size: image.Size, SentAt: image.SentAt}
			if roomName, isMember := roomNames[image.RoomID]; isMember {
				ownImage.RoomName = &roomName
			}

			result.Images = append(result.Images, ownImage)
		}

		return nil
	})
	if err != nil {
		return ListOwnImagesResult{}, err
	}

	return result, nil
}

// imageInAnyRoom also names the room when the person left it, so it must not leave
// this package.
type imageInAnyRoom struct {
	ID          uuid.UUID
	Description string
	Size        int
	SentAt      time.Time
	RoomID      uuid.UUID
}

type imageAndMessage = linq.Pair[models.Image, models.Message]

// largestImagesOf goes through the index on the person and the size from its end, so
// the database neither sorts the images nor reads their content.
func largestImagesOf(db *linq.DB, person string, most int) linq.Query[imageInAnyRoom] {
	return linq.Join(db.Source[models.Image](), db.Source[models.Message](),
		func(image models.Image) int { return image.MessagePosition },
		func(message models.Message) int { return message.Position },
	).
		Where(func(pair imageAndMessage) bool {
			// Someone is in every room that isn't deleted.
			return pair.Left.Person == person && db.Source[models.RoomMember]().Any(func(member models.RoomMember) bool {
				return member.RoomID == pair.Right.RoomID
			})
		}).
		OrderByDescending(func(pair imageAndMessage) any { return pair.Left.Size }).
		Take(most).
		Select(func(pair imageAndMessage) imageInAnyRoom {
			return imageInAnyRoom{
				ID: pair.Left.ID, Description: pair.Left.Description, Size: pair.Left.Size,
				SentAt: pair.Right.SentAt, RoomID: pair.Right.RoomID,
			}
		})
}

// roomNamesOf returns the names of the rooms that the person is in now, by ID.
func roomNamesOf(ctx context.Context, db *linq.DB, person string) (map[uuid.UUID]string, error) {
	rooms, err := db.NewSession().Source[models.Room]().AsNoTracking().Where(roomsOf(db, person)).ToList(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading the person's rooms: %w", err)
	}

	names := make(map[uuid.UUID]string, len(rooms))
	for _, room := range rooms {
		names[room.ID] = room.Name
	}

	return names, nil
}
