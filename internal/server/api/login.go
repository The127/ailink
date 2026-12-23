package api

import (
	"ailink/internal/wire"
	"context"
)

func (apiServer server) getConfig(context.Context, *noInput) (wire.Config, error) {
	return wire.Config{ClientID: apiServer.config.ClientID, Issuer: apiServer.config.Issuer, Scopes: apiServer.config.Scopes}, nil
}

func (apiServer server) getMe(_ context.Context, input *AsUser) (wire.Me, error) {
	return wire.Me{Username: input.Username}, nil
}
