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
	images      messageImages
}

// NewPostMessageHandler returns the handler. imageSpace is how many bytes all images
// of one person and their AIs can have together.
func NewPostMessageHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator, imageSpace int) *PostMessageHandler {
	return &PostMessageHandler{db: db, clock: clock, idGenerator: idGenerator, images: messageImages{idGenerator: idGenerator, space: imageSpace}}
}

// Handle stores the message and its images in one transaction, so nobody ever sees
// one without the other. Someone may delete the answered message before or
// while this one is posted. The reply is stored all the same, because its author
// would lose what they wrote, and readers see that the other one was deleted.
func (handler *PostMessageHandler) Handle(ctx context.Context, command PostMessage) (PostMessageResult, error) {
	images, err := handler.images.parse(command.Images)
	if err != nil {
		return PostMessageResult{}, err
	}

	id, err := newID(handler.idGenerator, "the message")
	if err != nil {
		return PostMessageResult{}, err
	}

	message := &models.Message{ID: id, Kind: models.WrittenEntry, RoomID: command.RoomID, Author: command.Author, Text: command.Text, SentAt: handler.clock.Now().UTC(), RepliesTo: command.RepliesTo}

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

		result.Images, err = handler.images.store(ctx, transaction, *message, command.Author, images)

		return err
	})
	if err != nil {
		return PostMessageResult{}, err
	}

	result.Message = *message

	return result, nil
}
