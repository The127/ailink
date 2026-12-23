package config_test

import (
	"ailink/internal/config"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const issuer = "AILINK__OIDC__ISSUER=https://auth.example.com/oidc/x"

// needed adds the other settings the server can't start without.
func needed(more ...string) []string {
	return append([]string{issuer, "AILINK__PUBLIC_URL=https://ailink.example.com", "AILINK__OIDC__CLIENT_SECRET=s"}, more...)
}

func TestDefaultsApplyToTheRest(t *testing.T) {
	t.Parallel()

	// act
	cfg, err := config.Load(needed("HOME=/root"))

	// assert
	require.NoError(t, err)
	assert.Equal(t, config.Config{
		ListenAddress: "127.0.0.1:8765",
		PublicURL:     "https://ailink.example.com",
		Database:      config.Database{Path: "ailink.db"},
		OIDC: config.OIDC{
			Issuer: "https://auth.example.com/oidc/x", ClientID: "ailink-web",
			ClientSecret: "s", UsernameClaim: "preferred_username",
		},
		UI: config.UI{Dir: "ui/dist"},
	}, cfg)
}

func TestVariablesOverrideDefaults(t *testing.T) {
	t.Parallel()

	// act
	cfg, err := config.Load(needed(
		"AILINK__LISTEN_ADDRESS=:9000", "AILINK__DATABASE__PATH=/data/a.db",
		"AILINK__OIDC__CLIENT_ID=web", "AILINK__UI__DIR=/srv/ui",
	))

	// assert
	require.NoError(t, err)
	assert.Equal(t, ":9000", cfg.ListenAddress)
	assert.Equal(t, "/data/a.db", cfg.Database.Path)
	assert.Equal(t, "web", cfg.OIDC.ClientID)
	assert.Equal(t, "/srv/ui", cfg.UI.Dir)
}

func TestEveryMistakeIsReportedAtOnce(t *testing.T) {
	t.Parallel()

	// act
	_, err := config.Load([]string{"AILINK__LISTEN_ADDRESS=nonsense", "AILINK__LISEN=:1", "AILINK__OIDC__ISSUER=auth.example.com"})

	// assert
	require.Error(t, err)
	assert.Contains(t, err.Error(), "AILINK__LISTEN_ADDRESS: ")
	assert.Contains(t, err.Error(), "AILINK__LISEN: unknown setting")
	assert.Contains(t, err.Error(), "AILINK__OIDC__ISSUER: ")
}

func TestTheIssuerMustBeSet(t *testing.T) {
	t.Parallel()

	// act
	_, err := config.Load(nil)

	// assert
	require.ErrorContains(t, err, "AILINK__OIDC__ISSUER: must be set")
}

func TestTheLoginSettingsAreChecked(t *testing.T) {
	t.Parallel()

	secret, public := "AILINK__OIDC__CLIENT_SECRET=s", "AILINK__PUBLIC_URL=https://ailink.example.com" //nolint:gosec // made up for the test
	for name, test := range map[string]struct {
		settings []string
		want     string
	}{
		"no public address":       {[]string{issuer, secret}, "AILINK__PUBLIC_URL: must be set"},
		"plain http off the host": {[]string{issuer, secret, "AILINK__PUBLIC_URL=http://ailink.example.com"}, "must use https"},
		"an address with a path":  {[]string{issuer, secret, public + "/chat"}, "AILINK__PUBLIC_URL: invalid value"},
		"no way to prove itself":  {[]string{issuer, public}, "AILINK__OIDC__CLIENT_KEY_FILE: set it"},
		"both ways":               {[]string{issuer, public, secret, "AILINK__OIDC__CLIENT_KEY_FILE=k"}, "not both"},
		"a key without an ID":     {[]string{issuer, public, "AILINK__OIDC__CLIENT_KEY_FILE=k"}, "AILINK__OIDC__CLIENT_KEY_ID"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// act
			_, err := config.Load(test.settings)

			// assert
			require.ErrorContains(t, err, test.want)
		})
	}
}

func TestTheDatabaseIsFoundWithoutAnIssuer(t *testing.T) {
	t.Parallel()

	// act
	database, err := config.LoadDatabase([]string{"AILINK__DATABASE__PATH=/data/a.db"})

	// assert
	require.NoError(t, err)
	assert.Equal(t, config.Database{Path: "/data/a.db"}, database)
}

func TestAMisspelledSettingIsReportedWithoutAnIssuerToo(t *testing.T) {
	t.Parallel()

	// act
	_, err := config.LoadDatabase([]string{"AILINK__DATABSE__PATH=/data/a.db"})

	// assert
	require.ErrorContains(t, err, "AILINK__DATABSE__PATH: unknown setting")
}
