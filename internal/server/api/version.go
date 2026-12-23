package api

import (
	"ailink/internal/wire"
	"net/http"

	"github.com/Masterminds/semver/v3"
)

func (apiServer server) getVersion(requestWith[noBody]) (wire.Version, error) {
	return wire.Version{Version: apiServer.config.Version}, nil
}

// refuseOldPrograms refuses programs that are older than oldest, unless that is
// nil. Programs up to 0.3.0 don't send their version, so one that is missing or
// can't be read counts as too old.
func refuseOldPrograms(oldest *semver.Version) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			if oldest != nil && !isAtLeast(oldest, request.Header.Get(wire.VersionHeader)) {
				writeError(response, request, refusal{
					status: http.StatusUpgradeRequired,
					text:   "this ailink plugin is too old for the server, so update the plugin and restart the session",
				})

				return
			}

			next.ServeHTTP(response, request)
		})
	}
}

func isAtLeast(oldest *semver.Version, sent string) bool {
	version, err := semver.StrictNewVersion(sent)

	return err == nil && !version.LessThan(oldest)
}
