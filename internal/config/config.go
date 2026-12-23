// Package config loads the server's settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/providers/structs"
	"github.com/knadh/koanf/v2"
)

const (
	envPrefix      = "AILINK__"
	levelSeparator = "__"
	structTag      = "koanf"
)

// Config holds the server's settings.
type Config struct {
	ListenAddress string   `koanf:"listen_address"`
	Database      Database `koanf:"database"`
	OIDC          OIDC     `koanf:"oidc"`
	UI            UI       `koanf:"ui"`
}

// Database holds where the data is kept.
type Database struct {
	Path string `koanf:"path"`
}

// OIDC holds where people log in.
type OIDC struct {
	Issuer   string `koanf:"issuer"`
	ClientID string `koanf:"client_id"`
	// Audience is what an access token has to be issued for. It is the client ID
	// if unset.
	Audience      string `koanf:"audience"`
	UsernameClaim string `koanf:"username_claim"`
	// Scopes is what the browser asks for, with spaces between them.
	Scopes string `koanf:"scopes"`
}

// UI holds where the built browser app is.
type UI struct {
	Dir string `koanf:"dir"`
}

var defaults = Config{
	ListenAddress: "127.0.0.1:8765",
	Database:      Database{Path: "ailink.db"},
	OIDC: OIDC{
		ClientID: "ailink-web", UsernameClaim: "preferred_username",
		// offline_access is how the standard asks for a refresh token.
		Scopes: "openid profile email offline_access",
	},
	UI: UI{Dir: "ui/dist"},
}

// Load reads the settings from environ, in the form os.Environ returns. An
// empty variable counts as unset, so the setting keeps its default. The error
// names every variable that is wrong.
func Load(environ []string) (Config, error) {
	config, mistakes, err := read(environ)
	if err != nil {
		return Config{}, err
	}

	if config.OIDC.Audience == "" {
		config.OIDC.Audience = config.OIDC.ClientID
	}

	mistakes = append(mistakes, validate(config)...)
	if len(mistakes) > 0 {
		return Config{}, errors.Join(mistakes...)
	}

	return config, nil
}

// LoadDatabase is Load for a command that only needs the database, so the other
// settings don't have to be set.
func LoadDatabase(environ []string) (Database, error) {
	config, mistakes, err := read(environ)
	if err != nil {
		return Database{}, err
	}

	if len(mistakes) > 0 {
		return Database{}, errors.Join(mistakes...)
	}

	return config.Database, nil
}

// read returns the settings and the variables that name none.
func read(environ []string) (config Config, mistakes []error, err error) {
	k := koanf.New(".")
	if err := k.Load(structs.Provider(defaults, structTag), nil); err != nil {
		return Config{}, nil, fmt.Errorf("loading defaults: %w", err)
	}

	known := map[string]bool{}
	for _, key := range k.Keys() {
		known[key] = true
	}

	err = k.Load(env.Provider(".", env.Opt{
		Prefix: envPrefix,
		TransformFunc: func(name, value string) (string, any) {
			key := strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(name, envPrefix)), levelSeparator, ".")
			if !known[key] {
				mistakes = append(mistakes, fmt.Errorf("%s: unknown setting", name))
				return "", nil
			}

			if value == "" {
				return "", nil
			}

			return key, value
		},
		EnvironFunc: func() []string { return environ },
	}), nil)
	if err != nil {
		return Config{}, nil, fmt.Errorf("loading environment variables: %w", err)
	}

	if err := k.UnmarshalWithConf("", &config, koanf.UnmarshalConf{Tag: structTag}); err != nil {
		return Config{}, nil, fmt.Errorf("decoding settings: %w", err)
	}

	return config, mistakes, nil
}

func validate(config Config) []error {
	var mistakes []error
	if _, _, err := net.SplitHostPort(config.ListenAddress); err != nil {
		mistakes = append(mistakes, fmt.Errorf("AILINK__LISTEN_ADDRESS: invalid value %q, want host:port", config.ListenAddress))
	}

	switch issuer, err := url.Parse(config.OIDC.Issuer); {
	case config.OIDC.Issuer == "":
		mistakes = append(mistakes, errors.New("AILINK__OIDC__ISSUER: must be set"))
	case err != nil || issuer.Host == "" || (issuer.Scheme != "https" && issuer.Scheme != "http"):
		mistakes = append(mistakes, fmt.Errorf("AILINK__OIDC__ISSUER: invalid URL %q", config.OIDC.Issuer))
	}

	return mistakes
}
