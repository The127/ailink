package queries

import (
	"ailink/internal/server/db"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every open page reads the list of rooms every 5 seconds. Without the index on
// the room, SQLite goes through the messages of every room for each of them.
func TestLookingForUnreadMessagesReadsOnlyThoseOfTheRoom(t *testing.T) {
	t.Parallel()

	// arrange
	path := filepath.Join(t.TempDir(), "ailink.db")
	database, err := db.Open(t.Context(), path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	connection, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = connection.Close() })

	for name, query := range map[string]interface{ ToSQL() (string, []any, error) }{
		"in the list of rooms": positionsInRooms(database.DB, "karo"),
		"in one room":          unreadAfter(database.DB, uuid.Must(uuid.NewV4()), "karo", 1),
	} {
		statement, args, err := query.ToSQL()
		require.NoError(t, err, name)

		// act
		steps, err := connection.QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+statement, args...)

		// assert
		require.NoError(t, err, name)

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
		require.NoError(t, steps.Close())
		assert.Contains(t, strings.Join(plan, "\n"), "ix_messages_room_id_position (room_id=?", name)
	}
}
