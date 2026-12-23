package api

import (
	"ailink/internal/wire"
)

func (apiServer server) getConfig(requestWith[noBody]) (wire.Config, error) {
	return wire.Config{ClientID: apiServer.config.ClientID, Issuer: apiServer.config.Issuer, Scopes: apiServer.config.Scopes}, nil
}

func (apiServer server) getMe(request requestWith[noBody]) (wire.Me, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return wire.Me{}, err
	}

	return wire.Me{Username: username}, nil
}
