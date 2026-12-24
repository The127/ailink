package queries

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Every open page with notifications asks for the newest message every 5 seconds.
func TestLookingForTheNewestMessageReadsOnlyThePersonsRooms(t *testing.T) {
	t.Parallel()

	// arrange
	planned := newPlannedDatabase(t)

	// act
	plan := planned.planOf(t, newestPositions(planned.database.DB, "karo"))

	// assert
	assert.Contains(t, plan, "ix_room_members_person (person=?)")
	assert.Contains(t, plan, "ix_messages_room_id_position (room_id=?)")
	assert.NotContains(t, plan, "SCAN")
}
