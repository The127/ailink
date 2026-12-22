package db_test

import (
	"ailink/internal/db"
	"ailink/internal/models"
	"bytes"
	"context"
	"database/sql"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/The127/golinq/linq"
	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestABackupOfARunningDatabaseHoldsWhatWasSaved(t *testing.T) {
	t.Parallel()

	// arrange: the database stays open, so what was saved may only be in the WAL file
	path := filepath.Join(t.TempDir(), "ailink.db")
	database := openDatabase(t, path)
	require.NoError(t, saveRoomWithMessage(t.Context(), database, "login fails"))

	var backup bytes.Buffer

	// act
	err := db.Backup(t.Context(), path, &backup)

	// assert
	require.NoError(t, err)
	restored := openDatabase(t, restore(t, backup.Bytes()))
	rooms, err := restored.NewSession().Source[models.Room]().ToList(t.Context())
	require.NoError(t, err)
	require.Len(t, rooms, 1)
	assert.Equal(t, "login fails", rooms[0].Name)
}

func TestABackupTakenWhileMessagesArriveIsConsistent(t *testing.T) {
	t.Parallel()

	// arrange: a writer that saves each room together with its message
	path := filepath.Join(t.TempDir(), "ailink.db")
	database := openDatabase(t, path)
	ctx, stop := context.WithCancel(t.Context())
	written := make(chan error, 1)

	go func() {
		for ctx.Err() == nil {
			if err := saveRoomWithMessage(context.WithoutCancel(ctx), database, "busy"); err != nil {
				written <- err

				return
			}
		}

		written <- nil
	}()

	var backups [5]bytes.Buffer

	// act
	for i := range backups {
		time.Sleep(20 * time.Millisecond) //nolint:forbidigo // lets the writer get on

		require.NoError(t, db.Backup(t.Context(), path, &backups[i]))
	}

	stop()

	// assert
	require.NoError(t, <-written, "the backups don't get in the writer's way")

	for _, backup := range backups {
		restored := restore(t, backup.Bytes())
		assert.Equal(t, "ok", integrity(t, restored))
		session := openDatabase(t, restored).NewSession()
		rooms, err := session.Source[models.Room]().ToList(t.Context())
		require.NoError(t, err)
		messages, err := session.Source[models.Message]().ToList(t.Context())
		require.NoError(t, err)
		assert.Len(t, messages, len(rooms))
	}
}

func TestABackupLeavesTheSchemaAsItIs(t *testing.T) {
	t.Parallel()

	// arrange: a database of an older version, which only the server may update
	path := filepath.Join(t.TempDir(), "ailink.db")
	before, err := os.ReadFile("testdata/before_uuids.sql")
	require.NoError(t, err)
	execute(t, path, string(before))

	var backup bytes.Buffer

	// act
	err = db.Backup(t.Context(), path, &backup)

	// assert
	require.NoError(t, err)
	assert.Equal(t, schema(t, path), schema(t, restore(t, backup.Bytes())))
	assert.NotContains(t, schema(t, path), "uuid")
}

func TestABackupOfAMissingDatabaseFailsAndCreatesNone(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")

	var backup bytes.Buffer

	// act
	err := db.Backup(t.Context(), path, &backup)

	// assert
	require.ErrorContains(t, err, path)
	assert.Empty(t, backup.Bytes())

	_, err = os.Stat(path)
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

func openDatabase(t *testing.T, path string) *linq.DB {
	t.Helper()

	database, closeDatabase, err := db.Open(t.Context(), path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = closeDatabase() })

	return database
}

func saveRoomWithMessage(ctx context.Context, database *linq.DB, name string) error {
	room := &models.Room{ID: uuid.Must(uuid.NewV7()), Name: name, OpenedBy: "karo"}
	message := &models.Message{ID: uuid.Must(uuid.NewV7()), RoomID: room.ID, Author: "karo", Text: "help"}

	session := database.NewSession()
	if err := session.Add(room); err != nil {
		return err
	}

	if err := session.Add(message); err != nil {
		return err
	}

	return session.SaveChanges(ctx)
}

func restore(t *testing.T, backup []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "restored.db")
	require.NoError(t, os.WriteFile(path, backup, 0o600))

	return path
}

func execute(t *testing.T, path, statements string) {
	t.Helper()

	connection, err := sql.Open("sqlite", path)
	require.NoError(t, err)

	defer func() { require.NoError(t, connection.Close()) }()

	_, err = connection.ExecContext(t.Context(), statements)
	require.NoError(t, err)
}

func integrity(t *testing.T, path string) string {
	t.Helper()

	return single(t, path, "PRAGMA integrity_check")
}

func schema(t *testing.T, path string) string {
	t.Helper()

	return single(t, path, "SELECT group_concat(sql, ';') FROM (SELECT sql FROM sqlite_schema ORDER BY name)")
}

func single(t *testing.T, path, query string) string {
	t.Helper()

	connection, err := sql.Open("sqlite", path)
	require.NoError(t, err)

	defer func() { require.NoError(t, connection.Close()) }()

	var value string
	require.NoError(t, connection.QueryRowContext(t.Context(), query).Scan(&value))

	return value
}
