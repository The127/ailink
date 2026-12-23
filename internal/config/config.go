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
	PublicURL     string   `koanf:"public_url"`
	Database      Database `koanf:"database"`
	OIDC          OIDC     `koanf:"oidc"`
	UI            UI       `koanf:"ui"`
}

// Database holds where the data is kept.
type Database struct {
	Path string `koanf:"path"`
}

// OIDC holds where people log in, and how ailink is registered there.
type OIDC struct {
	Issuer   string `koanf:"issuer"`
	ClientID string `koanf:"client_id"`
	// ClientKeyFile holds the private key for private_key_jwt. Without it,
	// ClientSecret is used.
	ClientKeyFile string `koanf:"client_key_file"`
	ClientKeyID   string `koanf:"client_key_id"`
	ClientSecret  string `koanf:"client_secret"`
	UsernameClaim string `koanf:"username_claim"`
}

// UI holds where the built browser app is.
type UI struct {
	Dir string `koanf:"dir"`
}

var defaults = Config{
	ListenAddress: "127.0.0.1:8765",
	Database:      Database{Path: "ailink.db"},
	OIDC:          OIDC{ClientID: "ailink-web", UsernameClaim: "preferred_username"},
	UI:            UI{Dir: "ui/dist"},
}

// Load reads the settings from environ, in the form os.Environ returns. An
// empty variable counts as unset, so the setting keeps its default. The error
// names every variable that is wrong.
func Load(environ []string) (Config, error) {
	config, mistakes, err := read(environ)
	if err != nil {
		return Config{}, err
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

	return append(mistakes, validateLogin(config)...)
}

func validateLogin(config Config) []error {
	var mistakes []error

	switch public, err := url.Parse(config.PublicURL); {
	case config.PublicURL == "":
		mistakes = append(mistakes, errors.New("AILINK__PUBLIC_URL: must be set to the address browsers use, like https://ailink.example.com"))
	case err != nil || public.Host == "" || public.Path != "" || public.RawQuery != "" || public.Fragment != "":
		mistakes = append(mistakes, fmt.Errorf("AILINK__PUBLIC_URL: invalid value %q, want a scheme and a host", config.PublicURL))
	// The session cookie must not travel in plain text.
	case public.Scheme != "https" && (public.Scheme != "http" || !isLoopback(public.Hostname())):
		mistakes = append(mistakes, fmt.Errorf("AILINK__PUBLIC_URL: %q must use https", config.PublicURL))
	}

	switch oidc := config.OIDC; {
	case oidc.ClientKeyFile == "" && oidc.ClientSecret == "":
		mistakes = append(mistakes, errors.New("AILINK__OIDC__CLIENT_KEY_FILE: set it, or set AILINK__OIDC__CLIENT_SECRET"))
	case oidc.ClientKeyFile != "" && oidc.ClientSecret != "":
		mistakes = append(mistakes, errors.New("AILINK__OIDC__CLIENT_SECRET: set it or AILINK__OIDC__CLIENT_KEY_FILE, not both"))
	case oidc.ClientKeyFile != "" && oidc.ClientKeyID == "":
		mistakes = append(mistakes, errors.New("AILINK__OIDC__CLIENT_KEY_ID: must be set with a key file"))
	}

	return mistakes
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}
