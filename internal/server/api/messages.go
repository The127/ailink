package api

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
)

type readMessagesInput struct {
	AsUser
	OfRoom
	AfterMessage
}

type readHistoryInput struct {
	AsUser
	OfRoom

	// Before is uuid.Nil if the caller left it out.
	Before uuid.UUID `query:"before" doc:"The ID of the oldest message you have. Leave it out to read the newest ones."`
}

type postMessageInput struct {
	AsUser
	OfRoom
	WithBody[wire.PostAsPerson]
}

type deleteMessageInput struct {
	AsUser
	OfMessage
}

type markRoomReadInput struct {
	AsUser
	OfMessage
}

func (apiServer server) readMessages(ctx context.Context, input *readMessagesInput) ([]wire.Message, error) {
	query := queries.WaitMessages{RoomID: input.RoomID, After: input.After, Person: input.Username}

	result, err := longPoll[queries.WaitMessagesResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return nil, err
	}

	return withImages(withQuotes(toWireList(result.Messages, toWireMessageFor(input.Username)), result.Answered), result.Images), nil
}

func (apiServer server) readHistory(ctx context.Context, input *readHistoryInput) (wire.History, error) {
	query := queries.ReadHistory{RoomID: input.RoomID, Before: input.Before, Person: input.Username}

	result, err := mediatr.Send[queries.ReadHistoryResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return wire.History{}, err
	}

	return wire.History{
		Messages:      withImages(withQuotes(toWireList(result.Messages, toWireMessageFor(input.Username)), result.Answered), result.Images),
		HasOlder:      result.HasOlder,
		FirstUnreadID: result.FirstUnreadID,
	}, nil
}

func (apiServer server) postMessage(ctx context.Context, input *postMessageInput) (wire.Message, error) {
	command := commands.PostMessage{
		RoomID: input.RoomID, Author: input.Username, Text: input.Body.Text, RepliesTo: input.Body.ReplyTo, Images: toNewImages(input.Body.Images),
	}

	result, err := mediatr.Send[commands.PostMessageResult](ctx, apiServer.config.Mediator, command)
	if err != nil {
		return wire.Message{}, err
	}

	message := withQuote(toWireMessageFor(input.Username)(result.Message), result.Answered)

	return withImages([]wire.Message{message}, result.Images)[0], nil
}

func toNewImages(sent []wire.NewImage) []commands.NewImage {
	images := make([]commands.NewImage, 0, len(sent))
	for _, image := range sent {
		images = append(images, commands.NewImage{Content: image.Content, Description: image.Description})
	}

	return images
}

func (apiServer server) deleteMessage(ctx context.Context, input *deleteMessageInput) error {
	command := commands.DeleteMessage{RoomID: input.RoomID, MessageID: input.MessageID, DeletedBy: input.Username}
	if _, err := mediatr.Send[commands.DeleteMessageResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}

func (apiServer server) markRoomRead(ctx context.Context, input *markRoomReadInput) error {
	command := commands.MovePersonReadPosition{RoomID: input.RoomID, MessageID: input.MessageID, Person: input.Username}
	if _, err := mediatr.Send[commands.MovePersonReadPositionResult](ctx, apiServer.config.Mediator, command); err != nil {
		return err
	}

	return nil
}
