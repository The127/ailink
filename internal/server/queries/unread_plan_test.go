package queries

import (
	"testing"

	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
)

// Every open page reads the list of rooms every 5 seconds. Without the index on
// the room, SQLite goes through the messages of every room for each of them.
func TestLookingForUnreadMessagesReadsOnlyThoseOfTheRoom(t *testing.T) {
	t.Parallel()

	// arrange
	planned := newPlannedDatabase(t)

	for name, query := range map[string]sqlQuery{
		"in the list of rooms": positionsInRooms(planned.database.DB, "karo"),
		"in one room":          unreadAfter(planned.database.DB, uuid.Must(uuid.NewV4()), "karo", 1),
	} {
		// act
		plan := planned.planOf(t, query)

		// assert
		assert.Contains(t, plan, "ix_messages_room_id_position (room_id=?", name)
	}
}
