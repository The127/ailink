// Package db opens the SQLite database.
package db

import (
	"ailink/internal/server/models"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/The127/golinq/dialect/sqlite"
	"github.com/The127/golinq/linq"
	_ "modernc.org/sqlite" // registers the "sqlite" driver

	_ "ailink/internal/server/db/migrations" // registers the schema changes
)

// secure_delete overwrites what is deleted with zeros. Without it, SQLite only
// marks the space as free, and the bytes stay in the file.
const settings = "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=secure_delete(1)"

// Database is an open database.
type Database struct {
	*linq.DB

	connection *sql.DB
}

// Open opens the database in the file at path, creates it if there is none and
// brings its schema up to date. Close it when done.
func Open(ctx context.Context, path string) (*Database, error) {
	connection, err := sql.Open("sqlite", "file:"+path+settings)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}

	// SQLite takes one writer at a time, so more connections only wait on each other.
	connection.SetMaxOpenConns(1)

	database := &Database{DB: linq.Open(connection, sqlite.Dialect{}), connection: connection}
	if err := database.setUp(ctx); err != nil {
		_ = connection.Close()
		return nil, fmt.Errorf("setting up %s: %w", path, err)
	}

	return database, nil
}

// Close closes the database.
func (database *Database) Close() error { return database.connection.Close() }

func (database *Database) setUp(ctx context.Context) error {
	if err := models.ConfigureModel(database.DB); err != nil {
		return err
	}

	// Checks the mapping of every entity in the model, so that a mistake shows
	// now and not at the first query of a type.
	if _, err := database.Snapshot(); err != nil {
		return err
	}

	if err := database.Migrate(ctx); err != nil {
		return err
	}

	if err := database.eraseOldCopies(ctx); err != nil {
		return err
	}

	// The server may have stopped between a deletion and its EraseDeleted.
	return database.EraseDeleted(ctx)
}

// eraseOldCopies writes a file from before secure_delete anew, once. Its free
// space can hold copies of messages, for example from a migration that copied
// the table. The file's user_version, which nothing else uses, says that it is done.
func (database *Database) eraseOldCopies(ctx context.Context) error {
	var fileVersion int
	if err := database.connection.QueryRowContext(ctx, "PRAGMA user_version").Scan(&fileVersion); err != nil {
		return fmt.Errorf("reading the version of the file: %w", err)
	}

	if fileVersion > 0 {
		return nil
	}

	for _, statement := range []string{"VACUUM", "PRAGMA user_version = 1"} {
		if _, err := database.connection.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("erasing old copies: %w", err)
		}
	}

	return nil
}

// EraseDeleted empties the write-ahead log, which still holds what was written
// before it was deleted. It fails if another program reads the database for so
// long that SQLite gives up.
func (database *Database) EraseDeleted(ctx context.Context) error {
	var busy, pages, movedPages int
	if err := database.connection.QueryRowContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &pages, &movedPages); err != nil {
		return fmt.Errorf("emptying the write-ahead log: %w", err)
	}

	if busy != 0 {
		return errors.New("emptying the write-ahead log: another program is reading the database")
	}

	return nil
}
