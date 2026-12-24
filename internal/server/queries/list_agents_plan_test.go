package queries

import (
	"testing"

	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
)

// Every open page reads the AIs of its room every 3 seconds. A long thread must
// not make that slower, so SQLite may only read the messages that a session got
// since its AI last wrote.
func TestLookingForWhatTheAIsGotDoesNotReadTheWholeThread(t *testing.T) {
	t.Parallel()

	// arrange
	planned := newPlannedDatabase(t)

	// act
	plan := planned.planOf(t, gotCandidates(planned.database.DB, uuid.Must(uuid.NewV4()), 1))

	// assert
	assert.Contains(t, plan, "ix_messages_room_id_position (room_id=? AND position>? AND position<?)")
	assert.NotContains(t, plan, "SCAN")
}

func TestLookingForPrivateNewsReadsOnlyTheChatsOfTheRoom(t *testing.T) {
	t.Parallel()

	// arrange
	planned := newPlannedDatabase(t)

	// act
	plan := planned.planOf(t, agentsWithPrivateNews(planned.database.DB, uuid.Must(uuid.NewV4()), "karo"))

	// assert
	assert.Contains(t, plan, "ix_private_messages_agent_id_position (agent_id=?")
	assert.NotContains(t, plan, "SCAN")
}
