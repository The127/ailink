package db_test

import (
	"ailink/internal/server/db"
	"ailink/internal/server/models"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/The127/golinq/dialect/sqlite"
	"github.com/The127/golinq/migrate"
)

const (
	beforeOneRow = "20261225134830_add_entry_kinds"
	inOneRow     = "20261225180219_keep_room_settings_in_one_row"
)

// Each person made other choices for the one room, and is named after them. The
// first word is about other people and the second about the person's own AIs.
const choicesInTwoTables = `
	INSERT INTO rooms (id, name, opened_by, opened_at, version)
	VALUES ('01a3f2c0-0000-7000-8000-000000000001', 'deploy hangs', 'karo', '2026-12-23 12:00:00 +0000 UTC', 1);
	INSERT INTO owner_room_settings (id, room_id, owner, answers_everyone)
	VALUES ('01a3f2c0-0000-7000-8000-000000000011', '01a3f2c0-0000-7000-8000-000000000001', 'everyone-nothing', true),
		('01a3f2c0-0000-7000-8000-000000000012', '01a3f2c0-0000-7000-8000-000000000001', 'ask-nothing', false),
		('01a3f2c0-0000-7000-8000-000000000013', '01a3f2c0-0000-7000-8000-000000000001', 'everyone-ask', true),
		('01a3f2c0-0000-7000-8000-000000000014', '01a3f2c0-0000-7000-8000-000000000001', 'ask-talk', false);
	INSERT INTO owner_room_talks (id, room_id, owner, allowed, sent_in_a_row)
	VALUES ('01a3f2c0-0000-7000-8000-000000000021', '01a3f2c0-0000-7000-8000-000000000001', 'ask-nothing', NULL, 3),
		('01a3f2c0-0000-7000-8000-000000000022', '01a3f2c0-0000-7000-8000-000000000001', 'everyone-ask', false, 4),
		('01a3f2c0-0000-7000-8000-000000000023', '01a3f2c0-0000-7000-8000-000000000001', 'ask-talk', true, 0),
		('01a3f2c0-0000-7000-8000-000000000024', '01a3f2c0-0000-7000-8000-000000000001', 'nothing-talk', true, 12),
		('01a3f2c0-0000-7000-8000-000000000025', '01a3f2c0-0000-7000-8000-000000000001', 'nothing-ask', false, 0),
		('01a3f2c0-0000-7000-8000-000000000026', '01a3f2c0-0000-7000-8000-000000000001', 'nothing-nothing', NULL, 5)`

func databaseBeforeOneRow(t *testing.T, path string) (*sql.DB, *migrate.Migrator) {
	t.Helper()

	before, err := os.ReadFile("testdata/before_uuids.sql")
	require.NoError(t, err)
	connection, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = connection.Close() })
	connection.SetMaxOpenConns(1)
	_, err = connection.ExecContext(t.Context(), string(before))
	require.NoError(t, err)

	migrator := migrate.NewMigrator(connection, sqlite.Dialect{}, migrate.Registered())
	require.NoError(t, migrator.Update(t.Context(), beforeOneRow))
	_, err = connection.ExecContext(t.Context(), choicesInTwoTables)
	require.NoError(t, err)

	return connection, migrator
}

func rowsOf(t *testing.T, connection *sql.DB, query string) []string {
	t.Helper()

	rows, err := connection.QueryContext(t.Context(), query)
	require.NoError(t, err)

	defer func() { _ = rows.Close() }()

	var found []string

	for rows.Next() {
		var row string
		require.NoError(t, rows.Scan(&row))
		found = append(found, row)
	}

	require.NoError(t, rows.Err())

	return found
}

func TestChoicesForARoomAndCountsStayWhenTheyMoveIntoOneRow(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	connection, migrator := databaseBeforeOneRow(t, path)

	// act: there, back and there again
	errForth := migrator.Update(t.Context(), inOneRow)
	errBack := migrator.Update(t.Context(), beforeOneRow)

	require.NoError(t, connection.Close())

	database, err := db.Open(t.Context(), path)

	// assert
	require.NoError(t, errForth)
	require.NoError(t, errBack)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	stored, err := database.NewSession().Source[models.OwnerRoomSettings]().AsNoTracking().ToList(t.Context())
	require.NoError(t, err)

	type choices struct{ answersEveryone, ownAgentsTalk *bool }

	choicesOf := map[string]choices{}
	for _, settings := range stored {
		choicesOf[settings.Owner] = choices{settings.AnswersEveryone, settings.OwnAgentsTalk}
	}

	yes, no := new(true), new(false)
	assert.Equal(t, map[string]choices{
		"everyone-nothing": {yes, nil},
		"ask-nothing":      {no, nil},
		"everyone-ask":     {yes, no},
		"ask-talk":         {no, yes},
		"nothing-talk":     {nil, yes},
		"nothing-ask":      {nil, no},
	}, choicesOf)

	counted, err := database.NewSession().Source[models.OwnerRoomTalk]().AsNoTracking().ToList(t.Context())
	require.NoError(t, err)

	sentBy := map[string]int{}
	for _, talk := range counted {
		sentBy[talk.Owner] = talk.SentInARow
	}

	assert.Equal(t, map[string]int{
		"ask-nothing": 3, "everyone-ask": 4, "ask-talk": 0, "nothing-talk": 12, "nothing-ask": 0, "nothing-nothing": 5,
	}, sentBy)
}

func TestAnOlderAilinkFindsTheChoicesForARoomInTwoTablesAgain(t *testing.T) {
	t.Parallel()

	// arrange
	connection, migrator := databaseBeforeOneRow(t, filepath.Join(t.TempDir(), "ailink.db"))
	settingsQuery := `SELECT id || ' ' || owner || ' ' || answers_everyone FROM owner_room_settings ORDER BY owner`
	talksQuery := `SELECT id || ' ' || owner || ' ' || coalesce(allowed, '-') || ' ' || sent_in_a_row FROM owner_room_talks ORDER BY owner`
	settingsBefore, talksBefore := rowsOf(t, connection, settingsQuery), rowsOf(t, connection, talksQuery)
	require.NoError(t, migrator.Update(t.Context(), inOneRow))

	// Chosen since then, when no AI had sent anything that counts, and taken back again.
	_, err := connection.ExecContext(t.Context(), `INSERT INTO owner_room_settings (id, room_id, owner, answers_everyone, own_agents_talk)
		VALUES ('01a3f2c0-0000-7000-8000-000000000031', '01a3f2c0-0000-7000-8000-000000000001', 'x-new', NULL, true),
			('01a3f2c0-0000-7000-8000-000000000032', '01a3f2c0-0000-7000-8000-000000000001', 'y-taken-back', NULL, NULL)`)
	require.NoError(t, err)

	// act
	err = migrator.Update(t.Context(), beforeOneRow)

	// assert
	require.NoError(t, err)
	assert.Equal(t, settingsBefore, rowsOf(t, connection, settingsQuery))
	assert.Equal(t, append(talksBefore, "01a3f2c0-0000-7000-8000-000000000031 x-new 1 0"), rowsOf(t, connection, talksQuery))
}
