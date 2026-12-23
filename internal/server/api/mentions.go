package api

import (
	"ailink/internal/server/queries"
	"ailink/internal/wire"

	"github.com/The127/mediatr"
)

var afterMentionParameter = queryParameter{
	name:        afterParameter.name,
	description: "The lastMessageId of your last request. Leave it out to get only that, without mentions.",
}

func (apiServer server) listMentions(request requestWith[noBody]) (wire.RecentMentions, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return wire.RecentMentions{}, err
	}

	afterID, err := request.queryID(afterMentionParameter)
	if err != nil {
		return wire.RecentMentions{}, err
	}

	query := queries.ListMentions{Username: username, After: afterID, OnlyLast: request.URL.Query().Get(afterParameter.name) == ""}

	result, err := mediatr.Send[queries.ListMentionsResult](request.Context(), apiServer.config.Mediator, query)
	if err != nil {
		return wire.RecentMentions{}, err
	}

	return wire.RecentMentions{LastMessageID: result.LastMessageID, Mentions: toWireList(result.Mentions, toWireMention)}, nil
}
