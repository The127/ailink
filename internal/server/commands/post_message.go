package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// PostMessage appends a person's message to a room's thread.
type PostMessage struct {
	RoomID uuid.UUID
	Author string
	Text   string
	// RepliesTo is the message of the room that this one answers, if it answers one.
	RepliesTo *uuid.UUID
	Images    []NewImage
}

// NewImage is an image as its sender describes it.
type NewImage struct {
	Content     []byte
	Description string
}

// PostMessageResult is the stored message.
type PostMessageResult struct {
	Message models.Message
	// Answered holds, by ID, the message that this one replies to.
	Answered map[uuid.UUID]models.Message
	// Images holds what is known about the message's images, by the ID of the message.
	Images map[uuid.UUID][]models.ImageInfo
}

// PostMessageHandler handles PostMessage.
type PostMessageHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
	imageSpace  int
}

// NewPostMessageHandler returns the handler. imageSpace is how many bytes all images
// of one person can have together.
func NewPostMessageHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator, imageSpace int) *PostMessageHandler {
	return &PostMessageHandler{db: db, clock: clock, idGenerator: idGenerator, imageSpace: imageSpace}
}

// Handle stores the message and its images in one transaction, so nobody ever sees
// one without the other. Someone may delete the answered message before or
// while this one is posted. The reply is stored all the same, because its author
// would lose what they wrote, and readers see that the other one was deleted.
func (handler *PostMessageHandler) Handle(ctx context.Context, command PostMessage) (PostMessageResult, error) {
	images, err := handler.parseImages(command.Author, command.Images)
	if err != nil {
		return PostMessageResult{}, err
	}

	id, err := newID(handler.idGenerator, "the message")
	if err != nil {
		return PostMessageResult{}, err
	}

	message := &models.Message{ID: id, RoomID: command.RoomID, Author: command.Author, Text: command.Text, SentAt: handler.clock.Now().UTC(), RepliesTo: command.RepliesTo}

	result := PostMessageResult{}

	err = inRoomAsMember(ctx, handler.db, command.RoomID, command.Author, func(ctx context.Context, transaction *linq.DB) error {
		var err error

		result.Answered, err = models.AnsweredMessages(ctx, transaction.NewSession(), command.RoomID, []models.Message{*message})
		if err != nil {
			return err
		}

		if err := requireAnswered(*message, result.Answered); err != nil {
			return err
		}

		if err := insertAsPerson(ctx, transaction, message); err != nil {
			return fmt.Errorf("storing the message: %w", err)
		}

		if err := handler.requireImageSpace(ctx, transaction, command.Author, images); err != nil {
			return err
		}

		if err := insertImages(ctx, transaction, *message, images); err != nil {
			return err
		}

		result.Images, err = models.ImagesOf(ctx, transaction, []models.Message{*message})

		return err
	})
	if err != nil {
		return PostMessageResult{}, err
	}

	result.Message = *message

	return result, nil
}

func (handler *PostMessageHandler) parseImages(person string, sent []NewImage) ([]models.Image, error) {
	if len(sent) > models.MostImages {
		return nil, fmt.Errorf("%w: a message can have %d of them", models.ErrBadImage, models.MostImages)
	}

	images := make([]models.Image, 0, len(sent))

	for place, newImage := range sent {
		image, err := models.ParseImage(newImage.Content, newImage.Description)
		if err != nil {
			return nil, err
		}

		if image.ID, err = newID(handler.idGenerator, "the image"); err != nil {
			return nil, err
		}

		image.Place, image.Person, image.Size = place, person, len(image.Content)
		images = append(images, image)
	}

	return images, nil
}

// requireImageSpace returns why the person can't store the images too, or nil if they
// can. The transaction has to have written something before. SQLite lets only one
// transaction write at a time, so no other upload can come between this sum and the
// images that are stored after it.
func (handler *PostMessageHandler) requireImageSpace(ctx context.Context, transaction *linq.DB, person string, images []models.Image) error {
	if len(images) == 0 {
		return nil
	}

	needed, err := models.ImageSizesOf(transaction, person).SumOf(ctx, func(size int) int { return size })
	if err != nil {
		return fmt.Errorf("adding up the person's images: %w", err)
	}

	for _, image := range images {
		needed += image.Size
	}

	if needed > handler.imageSpace {
		return fmt.Errorf("%w: all your images together can take %d MB. Delete messages with images to make space", models.ErrNoImageSpace, handler.imageSpace>>20)
	}

	return nil
}

func insertImages(ctx context.Context, transaction *linq.DB, message models.Message, images []models.Image) error {
	session := transaction.NewSession()

	for index := range images {
		images[index].MessagePosition = message.Position
		if err := session.Add(&images[index]); err != nil {
			return fmt.Errorf("storing an image: %w", err)
		}
	}

	if err := session.SaveChanges(ctx); err != nil {
		return fmt.Errorf("storing the images: %w", err)
	}

	return nil
}
