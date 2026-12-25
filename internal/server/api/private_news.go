package api

import (
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"

	"github.com/The127/mediatr"
)

func (apiServer server) listPrivateNews(ctx context.Context, input *AsUser) ([]wire.PrivateNews, error) {
	result, err := mediatr.Send[queries.ListPrivateNewsResult](ctx, apiServer.config.Mediator, queries.ListPrivateNews{Owner: input.Username})
	if err != nil {
		return nil, err
	}

	return toWireList(result.News, toWirePrivateNews), nil
}
