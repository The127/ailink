package api

import (
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"context"
)

type waitForChangesInput struct {
	AsUser

	Mark string `query:"mark" doc:"The mark of your last request. Leave it out to get every list."`
}

func (apiServer server) waitForChanges(ctx context.Context, input *waitForChangesInput) (wire.Changes, error) {
	query := queries.WaitChanges{Person: input.Username, Mark: input.Mark}

	result, err := longPoll[queries.WaitChangesResult](ctx, apiServer.config.Mediator, query)
	if err != nil {
		return wire.Changes{}, err
	}

	// Nothing changed in time, so the next request goes on from the same mark.
	if len(result.Lists) == 0 {
		return wire.Changes{Mark: input.Mark, Lists: []string{}}, nil
	}

	changes := wire.Changes{Mark: result.Mark}
	for _, list := range result.Lists {
		changes.Lists = append(changes.Lists, string(list))
	}

	return changes, nil
}
