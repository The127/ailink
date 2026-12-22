package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Backup writes a copy of the database in the file at path to to, as one SQLite
// file. A server may use the database meanwhile. The copy holds what was saved
// when Backup began, and the database keeps the schema it has.
func Backup(ctx context.Context, path string, to io.Writer) (err error) {
	// SQLite writes a copy only into a file. The folder keeps others from reading it.
	folder, err := os.MkdirTemp("", "ailink-backup-")
	if err != nil {
		return fmt.Errorf("making a folder for the copy: %w", err)
	}

	defer func() { err = errors.Join(err, os.RemoveAll(folder)) }()

	file := filepath.Join(folder, "ailink.db")
	if err := copyDatabase(ctx, path, file); err != nil {
		return fmt.Errorf("copying %s: %w", path, err)
	}

	copied, err := os.OpenInRoot(folder, filepath.Base(file))
	if err != nil {
		return fmt.Errorf("opening the copy: %w", err)
	}

	defer func() { err = errors.Join(err, copied.Close()) }()

	if _, err := io.Copy(to, copied); err != nil {
		return fmt.Errorf("writing the copy: %w", err)
	}

	return nil
}

func copyDatabase(ctx context.Context, path, target string) (err error) {
	// mode=rw doesn't create a database where there is none.
	connection, err := sql.Open("sqlite", "file:"+path+"?mode=rw&_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}

	defer func() { err = errors.Join(err, connection.Close()) }()

	// Reads in one transaction, so writers carry on and the copy has no half of a save.
	_, err = connection.ExecContext(ctx, "VACUUM INTO ?", target)

	return err
}
