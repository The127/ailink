package queries

import (
	"ailink/internal/server/models"
	"testing"
	"time"

	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSomeoneWhoIsRemovedDuringASearchFindsNothingInItsNextPart(t *testing.T) {
	t.Parallel()

	// arrange
	db := newPlannedDatabase(t).database.DB
	room := &models.Room{ID: uuid.Must(uuid.NewV7()), Name: "login", OpenedBy: "karo", OpenedAt: time.Now()}
	member := &models.RoomMember{ID: uuid.Must(uuid.NewV7()), RoomID: room.ID, Person: "sam"}

	session := db.NewSession()
	require.NoError(t, session.Add(room))
	require.NoError(t, session.Add(member))
	require.NoError(t, session.SaveChanges(t.Context()))

	for range 2 {
		require.NoError(t, session.Add(&models.Message{ID: uuid.Must(uuid.NewV7()), Kind: models.WrittenEntry, RoomID: room.ID, Author: "karo", Text: "ERR_42", SentAt: time.Now()}))
		require.NoError(t, session.SaveChanges(t.Context()))
	}

	query := SearchMessages{Person: "sam", Text: "err_42"}
	foundBefore, err := messagesHolding(db, query, 1, 2).ToList(t.Context())
	require.NoError(t, err)

	require.NoError(t, session.Remove(member))
	require.NoError(t, session.SaveChanges(t.Context()))

	// act
	foundAfter, err := messagesHolding(db, query, 0, 1).ToList(t.Context())

	// assert
	require.NoError(t, err)
	assert.Len(t, foundBefore, 1)
	assert.Empty(t, foundAfter)
}

// Without the bounds, a part would hold the database while it reads all messages.
func TestAPartOfASearchReadsOnlyItsOwnMessages(t *testing.T) {
	t.Parallel()

	// arrange
	planned := newPlannedDatabase(t)

	// act
	plan := planned.planOf(t, messagesHolding(planned.database.DB, SearchMessages{Person: "karo", Text: "login"}, 2_000, 4_000))

	// assert
	assert.Contains(t, plan, "rowid>? AND rowid<?")
	assert.NotContains(t, plan, "SCAN")
}
