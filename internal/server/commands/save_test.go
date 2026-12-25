package commands

import (
	"ailink/internal/server/db"
	"ailink/internal/server/models"
	"path/filepath"
	"testing"

	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/The127/golinq/linq"
)

func TestAnErrorOfTheChangePassesThroughAsItIs(t *testing.T) {
	t.Parallel()

	// arrange
	database := openDatabase(t)

	// act
	err := saveWithRetry(t.Context(), database, "removing the AI", func(*linq.Session) error { return models.ErrNoAgent })

	// assert
	assert.Equal(t, models.ErrNoAgent, err)
}

func TestAFailedSaveSaysWhatItWasFor(t *testing.T) {
	t.Parallel()

	// arrange
	database := openDatabase(t)
	messageID, unknownRoomID := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())

	// act
	err := saveWithRetry(t.Context(), database, "storing the message", func(session *linq.Session) error {
		return session.Add(&models.Message{ID: messageID, Kind: models.WrittenEntry, RoomID: unknownRoomID})
	})

	// assert
	require.ErrorIs(t, err, linq.ErrForeignKeyViolation)
	assert.ErrorContains(t, err, "storing the message: ")
}

func openDatabase(t *testing.T) *linq.DB {
	t.Helper()

	database, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "ailink.db"))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, database.Close()) })

	return database.DB
}
