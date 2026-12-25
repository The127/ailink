package api

import (
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"

	"github.com/The127/mediatr"
)

type searchMessagesInput struct {
	AsUser
	WithBody[wire.SearchMessages]
}

func (apiServer server) searchMessages(ctx context.Context, input *searchMessagesInput) (wire.FoundMessages, error) {
	query := queries.SearchMessages{Person: input.Username, Text: input.Body.Text}

	result, err := mediatr.Send[queries.SearchMessagesResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return wire.FoundMessages{}, err
	}

	return wire.FoundMessages{Messages: toWireList(result.Messages, toWireFoundMessage(query.Text)), HasMore: result.HasMore}, nil
}

func toWireFoundMessage(searched string) func(models.FoundMessage) wire.FoundMessage {
	return func(found models.FoundMessage) wire.FoundMessage {
		return wire.FoundMessage{
			RoomID: found.RoomID, RoomName: found.RoomName, MessageID: found.MessageID,
			Author: found.Author, SentAt: found.SentAt, Excerpt: found.Excerpt(searched),
		}
	}
}
