package hub

import (
	"sync"
	"testing"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/stretchr/testify/assert"
)

func newHubAt(now time.Time) *Hub {
	mockClock, _ := clock.NewMockClock(now)

	return New(mockClock)
}

var start = time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)

func TestChangesSinceAMarkAreThoseThatCameAfterIt(t *testing.T) {
	t.Parallel()

	// arrange
	hub := newHubAt(start)
	hub.Tell("karo", Rooms, Members)
	_, mark := hub.ChangedSince("karo", "")

	// act
	before, _ := hub.ChangedSince("karo", mark)

	hub.Tell("karo", Questions, Rooms)

	after, newMark := hub.ChangedSince("karo", mark)
	afterNewMark, _ := hub.ChangedSince("karo", newMark)

	// assert
	assert.Empty(t, before)
	assert.Equal(t, []List{Rooms, Questions}, after)
	assert.Empty(t, afterNewMark)
}

func TestEverythingChangedForAMarkThatTheHubDidNotGive(t *testing.T) {
	t.Parallel()

	hub := newHubAt(start)
	hub.Tell("karo", Rooms)
	_, mark := hub.ChangedSince("karo", "")

	restarted := newHubAt(start.Add(time.Second))
	restarted.Tell("karo", Rooms)

	for name, test := range map[string]struct {
		hub  *Hub
		mark string
	}{
		"none":              {hub, ""},
		"from before":       {restarted, mark},
		"not a mark":        {hub, "%d"},
		"only a number":     {hub, "1"},
		"ahead of the hub":  {hub, mark + "0"},
		"without its count": {hub, mark[:len(mark)-1]},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// act
			lists, _ := test.hub.ChangedSince("karo", test.mark)

			// assert
			assert.Equal(t, allLists, lists)
		})
	}
}

func TestAPersonLearnsNothingOfWhatOthersAreTold(t *testing.T) {
	t.Parallel()

	// arrange
	hub := newHubAt(start)
	changed, stopListening := hub.ListenAs("sam")
	_, mark := hub.ChangedSince("sam", "")

	defer stopListening()

	// act
	hub.Tell("karo", Rooms)

	lists, newMark := hub.ChangedSince("sam", mark)

	// assert
	assert.Empty(t, changed)
	assert.Empty(t, lists)
	assert.Equal(t, mark, newMark, "the mark gives away that something happened")
}

func TestTellWakesEveryTabOfThePerson(t *testing.T) {
	t.Parallel()

	// arrange
	hub := newHubAt(start)
	first, stopFirst := hub.ListenAs("karo")
	second, stopSecond := hub.ListenAs("karo")

	defer stopFirst()
	defer stopSecond()

	// act
	hub.Tell("karo", Rooms)

	// assert
	assert.Len(t, first, 1)
	assert.Len(t, second, 1)
}

func TestNoChangeIsLostBetweenTwoMarks(t *testing.T) {
	t.Parallel()

	// arrange
	const told = 2000

	hub := newHubAt(start)

	var telling sync.WaitGroup
	for range told {
		telling.Go(func() { hub.Tell("karo", Rooms) })
	}

	// act
	_, mark := hub.ChangedSince("karo", "")

	telling.Wait()

	_, last := hub.ChangedSince("karo", "")
	lists, newMark := hub.ChangedSince("karo", mark)

	// assert
	assert.Equal(t, last, newMark)

	if mark != last {
		assert.Equal(t, []List{Rooms}, lists)
	}
}

func TestASessionConnectsWhenItIsHeardForTheFirstTimeInAWhile(t *testing.T) {
	t.Parallel()

	// arrange
	mockClock, setTime := clock.NewMockClock(start)
	hub := New(mockClock)
	sessionID := uuid.Must(uuid.NewV4())

	var connected []uuid.UUID

	hub.OnConnect(func(sessionID uuid.UUID) { connected = append(connected, sessionID) })

	// act
	hub.Heard(sessionID)
	hub.Heard(sessionID)

	connectedAtFirst := len(connected)

	setTime(start.Add(connectedFor))
	hub.Heard(sessionID)

	// assert
	assert.Equal(t, 1, connectedAtFirst)
	assert.Equal(t, []uuid.UUID{sessionID, sessionID}, connected)
}
