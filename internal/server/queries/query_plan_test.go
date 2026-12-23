package queries

import (
	"ailink/internal/server/db"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type sqlQuery interface {
	ToSQL() (string, []any, error)
}

// plannedDatabase is an empty database that says how SQLite would run a query.
type plannedDatabase struct {
	database   *db.Database
	connection *sql.DB
}

func newPlannedDatabase(t *testing.T) plannedDatabase {
	t.Helper()

	path := filepath.Join(t.TempDir(), "ailink.db")
	database, err := db.Open(t.Context(), path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	connection, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = connection.Close() })

	return plannedDatabase{database: database, connection: connection}
}

// planOf returns one line for each step.
func (planned plannedDatabase) planOf(t *testing.T, query sqlQuery) string {
	t.Helper()

	statement, args, err := query.ToSQL()
	require.NoError(t, err)

	steps, err := planned.connection.QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+statement, args...)
	require.NoError(t, err)

	defer func() { _ = steps.Close() }()

	var plan []string

	for steps.Next() {
		var (
			id, parent, unused int
			detail             string
		)

		require.NoError(t, steps.Scan(&id, &parent, &unused, &detail))
		plan = append(plan, detail)
	}

	require.NoError(t, steps.Err())

	return strings.Join(plan, "\n")
}
