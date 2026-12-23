package api

import (
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"

	"github.com/The127/mediatr"
	"github.com/danielgtaylor/huma/v2"
	"github.com/gofrs/uuid/v5"
)

type listMentionsInput struct {
	After uuid.UUID `query:"after" doc:"The lastMessageId of your last request. Leave it out to get only that, without mentions."`

	leftOutAfter bool
}

// Resolve implements huma.Resolver. While there are no messages, the
// lastMessageId is uuid.Nil too, so After alone doesn't tell.
func (input *listMentionsInput) Resolve(ctx huma.Context) []error {
	input.leftOutAfter = ctx.Query("after") == ""

	return nil
}

func (apiServer server) listMentions(ctx context.Context, input *listMentionsInput) (wire.RecentMentions, error) {
	username, err := usernameFrom(ctx)
	if err != nil {
		return wire.RecentMentions{}, err
	}

	query := queries.ListMentions{Username: username, After: input.After, OnlyLast: input.leftOutAfter}

	result, err := mediatr.Send[queries.ListMentionsResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return wire.RecentMentions{}, err
	}

	return wire.RecentMentions{LastMessageID: result.LastMessageID, Mentions: toWireList(result.Mentions, toWireMention)}, nil
}
