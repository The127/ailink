package queries

import (
	"context"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPersonHasOneTurnAtATime(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		// arrange
		var turns personTurns

		finishFirst, err := turns.wait(t.Context(), "karo")
		require.NoError(t, err)

		secondStarted := false

		go func() {
			finishSecond, err := turns.wait(t.Context(), "karo")
			assert.NoError(t, err)

			secondStarted = true

			finishSecond()
		}()

		synctest.Wait()

		waited := !secondStarted

		// act
		finishFirst()
		synctest.Wait()

		// assert
		assert.True(t, waited)
		assert.True(t, secondStarted)
		assert.Empty(t, turns.byPerson)
	})
}

func TestNobodyWaitsForTheTurnOfAnotherPerson(t *testing.T) {
	t.Parallel()

	// arrange
	var turns personTurns

	finishKaro, err := turns.wait(t.Context(), "karo")
	require.NoError(t, err)

	defer finishKaro()

	// act
	finishSam, err := turns.wait(t.Context(), "sam")

	// assert
	require.NoError(t, err)
	finishSam()
}

func TestWhoeverGivesUpStopsWaitingForTheTurn(t *testing.T) {
	t.Parallel()

	// arrange
	var turns personTurns

	finish, err := turns.wait(t.Context(), "karo")
	require.NoError(t, err)

	cancelled, cancel := context.WithCancel(t.Context())
	cancel()

	// act
	_, err = turns.wait(cancelled, "karo")

	// assert
	require.ErrorIs(t, err, context.Canceled)
	finish()
	assert.Empty(t, turns.byPerson)
}
