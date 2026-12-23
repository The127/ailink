package config_test

import (
	"ailink/internal/config"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const issuer = "AILINK__OIDC__ISSUER=https://auth.example.com/oidc/x"

func TestDefaultsApplyWithOnlyTheIssuer(t *testing.T) {
	t.Parallel()

	// act
	cfg, err := config.Load([]string{issuer, "HOME=/root"})

	// assert
	require.NoError(t, err)
	assert.Equal(t, config.Config{
		ListenAddress: "127.0.0.1:8765",
		Database:      config.Database{Path: "ailink.db"},
		OIDC: config.OIDC{
			Issuer: "https://auth.example.com/oidc/x", ClientID: "ailink-web", Audience: "ailink-web",
			UsernameClaim: "preferred_username", Scopes: "openid profile email offline_access",
		},
		UI: config.UI{Dir: "ui/dist"},
	}, cfg)
}

func TestVariablesOverrideDefaults(t *testing.T) {
	t.Parallel()

	// act
	cfg, err := config.Load([]string{
		issuer, "AILINK__LISTEN_ADDRESS=:9000", "AILINK__DATABASE__PATH=/data/a.db",
		"AILINK__OIDC__CLIENT_ID=web", "AILINK__UI__DIR=/srv/ui",
		"AILINK__OIDC__AUDIENCE=api", "AILINK__OIDC__USERNAME_CLAIM=name", "AILINK__OIDC__SCOPES=openid api",
	})

	// assert
	require.NoError(t, err)
	assert.Equal(t, ":9000", cfg.ListenAddress)
	assert.Equal(t, "/data/a.db", cfg.Database.Path)
	assert.Equal(t, "web", cfg.OIDC.ClientID)
	assert.Equal(t, "api", cfg.OIDC.Audience)
	assert.Equal(t, "name", cfg.OIDC.UsernameClaim)
	assert.Equal(t, "openid api", cfg.OIDC.Scopes)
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
