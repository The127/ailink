package api

import (
	"ailink/internal/wire"
	"context"
	"net/http"

	"github.com/Masterminds/semver/v3"
	"github.com/danielgtaylor/huma/v2"
)

func (apiServer server) getVersion(context.Context, *noInput) (wire.Version, error) {
	return wire.Version{Version: apiServer.config.Version}, nil
}

// refuseOldPrograms refuses programs that are older than oldest, unless that is
// nil. Programs up to 0.3.0 don't send their version, so one that is missing or
// can't be read counts as too old.
func refuseOldPrograms(api huma.API, oldest *semver.Version) humaMiddleware {
	return func(ctx huma.Context, next func(huma.Context)) {
		if oldest != nil && !isAtLeast(oldest, ctx.Header(wire.VersionHeader)) {
			writeRefusal(api, ctx, refusal{
				status: http.StatusUpgradeRequired,
				text:   "this ailink plugin is too old for the server, so update the plugin and restart the session",
			})

			return
		}

		next(ctx)
	}
}

func isAtLeast(oldest *semver.Version, sent string) bool {
	version, err := semver.StrictNewVersion(sent)

	return err == nil && !version.LessThan(oldest)
}
