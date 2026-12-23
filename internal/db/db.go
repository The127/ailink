// Package db opens the SQLite database.
package db

import (
	"ailink/internal/models"
	"context"
	"database/sql"
	"fmt"

	"github.com/The127/golinq/dialect/sqlite"
	"github.com/The127/golinq/linq"
	_ "modernc.org/sqlite" // registers the "sqlite" driver

	_ "ailink/internal/db/migrations" // registers the schema changes
)

// Open opens the database in the file at path, creates it if there is none and
// brings its schema up to date. Call close when done.
func Open(ctx context.Context, path string) (database *linq.DB, closeDatabase func() error, err error) {
	connection, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, nil, fmt.Errorf("opening %s: %w", path, err)
	}

	// SQLite takes one writer at a time, so more connections only wait on each other.
	connection.SetMaxOpenConns(1)
	database = linq.Open(connection, sqlite.Dialect{})

	err = models.ConfigureModel(database)
	if err == nil {
		// Finds mapping mistakes now, not at the first query of a type.
		err = database.Validate(linq.EntityOf[models.Room](), linq.EntityOf[models.Message](),
			linq.EntityOf[models.Invite](), linq.EntityOf[models.Agent](),
			linq.EntityOf[models.Session]())
	}

	if err == nil {
		err = database.Migrate(ctx)
	}

	if err != nil {
		_ = connection.Close()
		return nil, nil, fmt.Errorf("setting up %s: %w", path, err)
	}

	return database, connection.Close, nil
}
