package config_test

import (
	"ailink/internal/server/config"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const issuer = "AILINK__OIDC__ISSUER=https://auth.example.com/oidc/x"

func TestDefaultsApplyWithOnlyTheIssuer(t *testing.T) {
	t.Parallel()

	// act
	loaded, err := config.Load([]string{issuer, "HOME=/root"})

	// assert
	require.NoError(t, err)
	assert.Equal(t, config.Config{
		ListenAddress: "127.0.0.1:8765",
		Database:      config.Database{Path: "ailink.db"},
		OIDC: config.OIDC{
			Issuer: "https://auth.example.com/oidc/x", ClientID: "ailink-web", Audience: "ailink-web",
			UsernameClaim: "preferred_username", Scopes: "openid profile email offline_access",
		},
		Agents: config.Agents{DaysWithoutOwner: 30},
		Images: config.Images{MegabytesPerPerson: 500},
	}, loaded)
}

func TestVariablesOverrideDefaults(t *testing.T) {
	t.Parallel()

	// act
	loaded, err := config.Load([]string{
		issuer, "AILINK__LISTEN_ADDRESS=:9000", "AILINK__DATABASE__PATH=/data/a.db",
		"AILINK__OIDC__CLIENT_ID=web", "AILINK__UI__DIR=/srv/ui",
		"AILINK__OIDC__AUDIENCE=api", "AILINK__OIDC__USERNAME_CLAIM=name", "AILINK__OIDC__SCOPES=openid api",
		"AILINK__AGENTS__DAYS_WITHOUT_OWNER=7", "AILINK__IMAGES__MEGABYTES_PER_PERSON=50",
		"AILINK__PEOPLE__SUGGEST_EVERYONE=true",
	})

	// assert
	require.NoError(t, err)
	assert.Equal(t, ":9000", loaded.ListenAddress)
	assert.Equal(t, "/data/a.db", loaded.Database.Path)
	assert.Equal(t, "web", loaded.OIDC.ClientID)
	assert.Equal(t, "api", loaded.OIDC.Audience)
	assert.Equal(t, "name", loaded.OIDC.UsernameClaim)
	assert.Equal(t, "openid api", loaded.OIDC.Scopes)
	assert.Equal(t, "/srv/ui", loaded.UI.Dir)
	assert.Equal(t, 7, loaded.Agents.DaysWithoutOwner)
	assert.Equal(t, 50, loaded.Images.MegabytesPerPerson)
	assert.True(t, loaded.People.SuggestEveryone)
}

func TestEveryMistakeIsReportedAtOnce(t *testing.T) {
	t.Parallel()

	// act
	_, err := config.Load([]string{
		"AILINK__LISTEN_ADDRESS=nonsense", "AILINK__LISEN=:1", "AILINK__OIDC__ISSUER=auth.example.com",
		"AILINK__AGENTS__DAYS_WITHOUT_OWNER=never", "AILINK__IMAGES__MEGABYTES_PER_PERSON=all",
		"AILINK__PEOPLE__SUGGEST_EVERYONE=maybe",
	})

	// assert
	require.Error(t, err)
	assert.Contains(t, err.Error(), "AILINK__LISTEN_ADDRESS: ")
	assert.Contains(t, err.Error(), "AILINK__LISEN: unknown setting")
	assert.Contains(t, err.Error(), "AILINK__OIDC__ISSUER: ")
	assert.Contains(t, err.Error(), "AILINK__AGENTS__DAYS_WITHOUT_OWNER: ")
	assert.Contains(t, err.Error(), "AILINK__IMAGES__MEGABYTES_PER_PERSON: ")
	assert.Contains(t, err.Error(), "AILINK__PEOPLE__SUGGEST_EVERYONE: ")
}

func TestTheIssuerMustBeSet(t *testing.T) {
	t.Parallel()

	// act
	_, err := config.Load(nil)

	// assert
	require.ErrorContains(t, err, "AILINK__OIDC__ISSUER: must be set")
}

func TestTheDaysWithoutAnOwnerMustMakeSense(t *testing.T) {
	t.Parallel()

	for value, allowed := range map[string]bool{
		"1": true, "3650": true, "": true,
		"0": false, "-1": false, "3651": false, "1.5": false, "30d": false, " 30": false, "99999999999999999999": false,
	} {
		// act
		_, err := config.Load([]string{issuer, "AILINK__AGENTS__DAYS_WITHOUT_OWNER=" + value})

		// assert
		if allowed {
			require.NoError(t, err, value)
		} else {
			require.ErrorContains(t, err, "AILINK__AGENTS__DAYS_WITHOUT_OWNER: invalid value", value)
		}
	}
}

func TestTheSpaceForImagesMustMakeSense(t *testing.T) {
	t.Parallel()

	for value, allowed := range map[string]bool{
		"1": true, "1000000": true, "": true,
		"0": false, "-1": false, "1000001": false, "0.5": false, "500MB": false, "99999999999999999999": false,
	} {
		// act
		_, err := config.Load([]string{issuer, "AILINK__IMAGES__MEGABYTES_PER_PERSON=" + value})

		// assert
		if allowed {
			require.NoError(t, err, value)
		} else {
			require.ErrorContains(t, err, "AILINK__IMAGES__MEGABYTES_PER_PERSON: invalid value", value)
		}
	}
}

func TestEveryoneIsOnlySuggestedWithTheWordTrue(t *testing.T) {
	t.Parallel()

	for value, want := range map[string]bool{"true": true, "false": false, "": false} {
		// act
		loaded, err := config.Load([]string{issuer, "AILINK__PEOPLE__SUGGEST_EVERYONE=" + value})

		// assert
		require.NoError(t, err, value)
		assert.Equal(t, want, loaded.People.SuggestEveryone, value)
	}

	for _, value := range []string{"1", "0", "yes", "True", " true"} {
		// act
		_, err := config.Load([]string{issuer, "AILINK__PEOPLE__SUGGEST_EVERYONE=" + value})

		// assert
		require.ErrorContains(t, err, "AILINK__PEOPLE__SUGGEST_EVERYONE: invalid value", value)
	}
}
