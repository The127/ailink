package queries

import (
	"testing"

	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
)

// Every open page looks for private messages every 3 seconds.
func TestLookingForPrivateNewsReadsOnlyTheChatsOfThePersonsAIs(t *testing.T) {
	t.Parallel()

	// arrange
	planned := newPlannedDatabase(t)

	for name, query := range map[string]sqlQuery{
		"in every room": privateNewsOf(planned.database.DB, "karo"),
		"in one room":   privateNewsInRoom(planned.database.DB, uuid.Must(uuid.NewV4()), "karo"),
	} {
		// act
		plan := planned.planOf(t, query)

		// assert
		assert.Contains(t, plan, "ix_agents_room_id_owner_name (room_id=? AND owner=?)", name)
		assert.Contains(t, plan, "ix_private_messages_agent_id_position (agent_id=?)", name)
		assert.NotContains(t, plan, "SCAN", name)
	}
}
