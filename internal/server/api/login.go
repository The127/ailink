package api

import (
	"ailink/internal/wire"
	"net/http"
)

func (apiServer server) getConfig(*http.Request) (any, error) {
	return wire.Config{ClientID: apiServer.config.ClientID, Issuer: apiServer.config.Issuer, Scopes: apiServer.config.Scopes}, nil
}

func (apiServer server) getMe(request *http.Request) (any, error) {
	username, err := usernameFrom(request.Context())
	if err != nil {
		return nil, err
	}

	return wire.Me{Username: username}, nil
}
