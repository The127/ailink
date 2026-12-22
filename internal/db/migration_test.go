package db_test

import (
	"ailink/internal/db"
	"ailink/internal/models"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestADatabaseWithNumbersKeepsItsDataWithUUIDs(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	before, err := os.ReadFile("testdata/before_uuids.sql")
	require.NoError(t, err)
	connection, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	_, err = connection.ExecContext(t.Context(), string(before))
	require.NoError(t, err)
	require.NoError(t, connection.Close())

	// act
	database, closeDatabase, err := db.Open(t.Context(), path)

	// assert
	require.NoError(t, err)
	t.Cleanup(func() { _ = closeDatabase() })

	session := database.NewSession()
	rooms, err := session.Source[models.Room]().AsNoTracking().OrderByDescending(func(r models.Room) any { return r.ID }).ToList(t.Context())
	require.NoError(t, err)
	messages, err := session.Source[models.Message]().AsNoTracking().OrderBy(func(m models.Message) any { return m.Position }).ToList(t.Context())
	require.NoError(t, err)
	agents, err := session.Source[models.Agent]().AsNoTracking().ToList(t.Context())
	require.NoError(t, err)
	invites, err := session.Source[models.Invite]().AsNoTracking().ToList(t.Context())
	require.NoError(t, err)

	require.Len(t, rooms, 2)
	require.Len(t, messages, 4)
	require.Len(t, agents, 1)
	require.Len(t, invites, 1)

	login, upload := rooms[1], rooms[0]
	assert.Equal(t, "login fails", login.Name, "the older room sorts last")
	assert.Equal(t, byte(7), login.ID.Version())
	stamp, err := uuid.TimestampFromV7(login.ID)
	require.NoError(t, err)
	opened, err := stamp.Time()
	require.NoError(t, err)
	assert.WithinDuration(t, login.OpenedAt, opened, 2e6, "the ID tells when the room was opened")

	for _, message := range messages {
		made, err := uuid.TimestampFromV7(message.ID)
		require.NoError(t, err)
		at, err := made.Time()
		require.NoError(t, err)
		assert.WithinDuration(t, message.SentAt, at, 2e6, "the ID of %q tells when it was sent", message.Text)
	}

	assert.Equal(t, []int{1, 2, 3, 4}, []int{messages[0].Position, messages[1].Position, messages[2].Position, messages[3].Position})
	assert.Equal(t, []uuid.UUID{login.ID, login.ID, login.ID, upload.ID},
		[]uuid.UUID{messages[0].RoomID, messages[1].RoomID, messages[2].RoomID, messages[3].RoomID})
	assert.Equal(t, &messages[1].ID, messages[2].Approves, "the approval still points at its question")
	assert.Nil(t, messages[0].Approves)

	assert.Equal(t, login.ID, agents[0].RoomID)
	assert.Equal(t, 2, agents[0].LastReadPosition)
	assert.Equal(t, "token-hash", agents[0].TokenHash)
	assert.Equal(t, upload.ID, invites[0].RoomID)
}
