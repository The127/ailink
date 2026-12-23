package api

import (
	"ailink/internal/wire"
	"context"
)

func (apiServer server) getConfig(context.Context, *noInput) (wire.Config, error) {
	return wire.Config{ClientID: apiServer.config.ClientID, Issuer: apiServer.config.Issuer, Scopes: apiServer.config.Scopes}, nil
}

func (apiServer server) getMe(ctx context.Context, _ *noInput) (wire.Me, error) {
	username, err := usernameFrom(ctx)
	if err != nil {
		return wire.Me{}, err
	}

	return wire.Me{Username: username}, nil
}
