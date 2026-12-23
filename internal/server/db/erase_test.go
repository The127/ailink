package db_test

import (
	"ailink/internal/server/db"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const secret = "hunter2-is-my-password"

func filesHold(t *testing.T, path, text string) bool {
	t.Helper()

	folder, name := os.DirFS(filepath.Dir(path)), filepath.Base(path)

	for _, file := range []string{name, name + "-wal"} {
		data, err := fs.ReadFile(folder, file)
		if !errors.Is(err, fs.ErrNotExist) {
			require.NoError(t, err)
		}

		if strings.Contains(string(data), text) {
			return true
		}
	}

	return false
}

func TestOpeningErasesWhatAnOlderVersionLeftInTheFile(t *testing.T) {
	t.Parallel()

	// arrange: a file from before secure_delete, with the text in its free space
	path := filepath.Join(t.TempDir(), "ailink.db")
	database, err := db.Open(t.Context(), path)
	require.NoError(t, err)
	require.NoError(t, database.Close())

	older, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	_, err = older.ExecContext(t.Context(), `
		PRAGMA user_version = 0;
		CREATE TABLE copy (text TEXT);
		INSERT INTO copy VALUES ('`+secret+`');
		DROP TABLE copy;`)
	require.NoError(t, err)
	require.NoError(t, older.Close())
	require.True(t, filesHold(t, path, secret))

	// act
	database, err = db.Open(t.Context(), path)

	// assert
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })
	assert.False(t, filesHold(t, path, secret))
}

func TestOpeningErasesADeletionThatTheServerDidNotFinish(t *testing.T) {
	t.Parallel()

	// arrange: the files as they are if the server is killed right after a deletion
	source := t.TempDir()
	killed, err := db.Open(t.Context(), filepath.Join(source, "ailink.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = killed.Close() })

	for _, statement := range []string{
		"CREATE TABLE said (text TEXT)", "INSERT INTO said VALUES ('" + secret + "')", "UPDATE said SET text = ''",
	} {
		_, err = killed.ExecuteSQL(t.Context(), statement)
		require.NoError(t, err)
	}

	copied := t.TempDir()
	require.NoError(t, os.CopyFS(copied, os.DirFS(source)))
	require.NoError(t, os.Remove(filepath.Join(copied, "ailink.db-shm")))

	path := filepath.Join(copied, "ailink.db")
	require.True(t, filesHold(t, path, secret))

	// act
	database, err := db.Open(t.Context(), path)

	// assert
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })
	assert.False(t, filesHold(t, path, secret))
}

func TestErasingFailsWhileAnotherProgramReadsAndWorksAfterwards(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	database, err := db.Open(t.Context(), path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	for _, statement := range []string{
		"PRAGMA busy_timeout = 10", "CREATE TABLE said (text TEXT)", "INSERT INTO said VALUES ('" + secret + "')",
	} {
		_, err = database.ExecuteSQL(t.Context(), statement)
		require.NoError(t, err)
	}

	other, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = other.Close() })
	reading, err := other.BeginTx(t.Context(), nil)
	require.NoError(t, err)

	var text string
	require.NoError(t, reading.QueryRowContext(t.Context(), "SELECT text FROM said").Scan(&text))
	_, err = database.ExecuteSQL(t.Context(), "UPDATE said SET text = ''")
	require.NoError(t, err)

	// act
	errWhileReading := database.EraseDeleted(t.Context())
	require.NoError(t, reading.Rollback())
	errAfterwards := database.EraseDeleted(t.Context())

	// assert
	require.ErrorContains(t, errWhileReading, "another program is reading the database")
	require.NoError(t, errAfterwards)
	assert.False(t, filesHold(t, path, secret))
}
