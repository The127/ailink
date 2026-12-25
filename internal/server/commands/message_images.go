package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
)

// NewImage is an image as its sender describes it.
type NewImage struct {
	Content     []byte
	Description string
}

// messageImages is what every way to post a message with images has in common.
type messageImages struct {
	idGenerator uuid.Generator
	// space is how many bytes all images of one person can have together.
	space int
}

// parse returns what was sent as images, or why it can't be posted.
func (messageImages messageImages) parse(sent []NewImage) ([]models.Image, error) {
	if len(sent) > models.MostImages {
		return nil, fmt.Errorf("%w: a message can have %d of them", models.ErrBadImage, models.MostImages)
	}

	images := make([]models.Image, 0, len(sent))

	for place, newImage := range sent {
		image, err := models.ParseImage(newImage.Content, newImage.Description)
		if err != nil {
			return nil, err
		}

		if image.ID, err = newID(messageImages.idGenerator, "the image"); err != nil {
			return nil, err
		}

		image.Place, image.Size = place, len(image.Content)
		images = append(images, image)
	}

	return images, nil
}

// store adds the images to the message, which the transaction has to have stored
// before. They count for the person, who wrote the message or owns the AI that did. It
// returns what is known about them, by the ID of the message.
func (messageImages messageImages) store(ctx context.Context, transaction *linq.DB, message models.Message, person string, images []models.Image) (map[uuid.UUID][]models.ImageInfo, error) {
	if len(images) == 0 {
		return map[uuid.UUID][]models.ImageInfo{}, nil
	}

	if err := messageImages.requireSpace(ctx, transaction, person, images); err != nil {
		return nil, err
	}

	if err := insertImages(ctx, transaction, message, person, images); err != nil {
		return nil, err
	}

	return models.ImagesOf(ctx, transaction, []models.Message{message})
}

// requireSpace returns why the person can't store the images too, or nil if they
// can. The transaction has to have written something before. SQLite lets only one
// transaction write at a time, so no other upload can come between this sum and the
// images that are stored after it.
func (messageImages messageImages) requireSpace(ctx context.Context, transaction *linq.DB, person string, images []models.Image) error {
	needed, err := models.ImageSizesOf(transaction, person).SumOf(ctx, func(size int) int { return size })
	if err != nil {
		return fmt.Errorf("adding up the person's images: %w", err)
	}

	for _, image := range images {
		needed += image.Size
	}

	if needed > messageImages.space {
		return fmt.Errorf("%w: all images of a person and their AIs together can take %d MB. Deleting messages with images makes space", models.ErrNoImageSpace, messageImages.space>>20)
	}

	return nil
}

// requireDescriptions refuses images that someone who can't see them knows nothing about.
func requireDescriptions(images []models.Image) error {
	for _, image := range images {
		if image.Description == "" {
			return fmt.Errorf("%w: describe each image", models.ErrBadImage)
		}
	}

	return nil
}

func insertImages(ctx context.Context, transaction *linq.DB, message models.Message, person string, images []models.Image) error {
	session := transaction.NewSession()

	for index := range images {
		images[index].MessagePosition, images[index].Person = message.Position, person
		if err := session.Add(&images[index]); err != nil {
			return fmt.Errorf("storing an image: %w", err)
		}
	}

	if err := session.SaveChanges(ctx); err != nil {
		return fmt.Errorf("storing the images: %w", err)
	}

	return nil
}
