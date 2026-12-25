// Package config loads the server's settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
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
	Agents        Agents   `koanf:"agents"`
	Images        Images   `koanf:"images"`
	People        People   `koanf:"people"`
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

// UI holds where a browser app is that replaces the built-in one.
type UI struct {
	Dir string `koanf:"dir"`
}

// Agents holds what AIs may do.
type Agents struct {
	// DaysWithoutOwner is how long an owner can stay away from the browser app
	// before their AIs lose access.
	DaysWithoutOwner int `koanf:"days_without_owner"`
}

// Images holds what people may do with images.
type Images struct {
	// MegabytesPerPerson is how much space all images of one person can take together.
	MegabytesPerPerson int `koanf:"megabytes_per_person"`
}

// People holds what people learn about each other.
type People struct {
	// SuggestEveryone says that whoever invites someone is suggested everyone who has
	// used ailink, and not only the people they share a room with.
	SuggestEveryone bool `koanf:"suggest_everyone"`
}

// wholeNumber is what a setting with a number may be.
type wholeNumber struct {
	unit string
	most int
}

// wholeNumbers are the settings with a number, by key. Each is at least 1.
var wholeNumbers = map[string]wholeNumber{
	"agents.days_without_owner":   {unit: "days", most: 3650},
	"images.megabytes_per_person": {unit: "megabytes", most: 1_000_000},
}

// yesOrNo are the settings that are either on or off, by key.
var yesOrNo = map[string]bool{
	"people.suggest_everyone": true,
}

var defaults = Config{
	ListenAddress: "127.0.0.1:8765",
	Database:      Database{Path: "ailink.db"},
	OIDC: OIDC{
		ClientID: "ailink-web", UsernameClaim: "preferred_username",
		// offline_access is how the standard asks for a refresh token.
		Scopes: "openid profile email offline_access",
	},
	Agents: Agents{DaysWithoutOwner: 30},
	Images: Images{MegabytesPerPerson: 500},
}

// Load reads the settings from environ, in the form os.Environ returns. An
// empty variable counts as unset, so the setting keeps its default. The error
// names every variable that is wrong.
func Load(environ []string) (Config, error) {
	settings := koanf.New(".")
	if err := settings.Load(structs.Provider(defaults, structTag), nil); err != nil {
		return Config{}, fmt.Errorf("loading defaults: %w", err)
	}

	known := map[string]bool{}
	for _, key := range settings.Keys() {
		known[key] = true
	}

	var mistakes []error

	err := settings.Load(env.Provider(".", env.Opt{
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

			if allowed, isNumber := wholeNumbers[key]; isNumber {
				number, err := allowed.parse(name, value)
				if err != nil {
					mistakes = append(mistakes, err)
					return "", nil
				}

				return key, number
			}

			if yesOrNo[key] {
				isOn, err := parseYesOrNo(name, value)
				if err != nil {
					mistakes = append(mistakes, err)
					return "", nil
				}

				return key, isOn
			}

			return key, value
		},
		EnvironFunc: func() []string { return environ },
	}), nil)
	if err != nil {
		return Config{}, fmt.Errorf("loading environment variables: %w", err)
	}

	var config Config
	if err := settings.UnmarshalWithConf("", &config, koanf.UnmarshalConf{Tag: structTag}); err != nil {
		return Config{}, fmt.Errorf("decoding settings: %w", err)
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

func (allowed wholeNumber) parse(name, value string) (int, error) {
	number, err := strconv.Atoi(value)
	if err != nil || number < 1 || number > allowed.most {
		return 0, fmt.Errorf("%s: invalid value %q, want a whole number of %s from 1 to %d", name, value, allowed.unit, allowed.most)
	}

	return number, nil
}

// parseYesOrNo takes only two words, so that nobody turns something on by mistake.
func parseYesOrNo(name, value string) (bool, error) {
	switch value {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("%s: invalid value %q, want true or false", name, value)
	}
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
