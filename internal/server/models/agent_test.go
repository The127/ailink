package models

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/The127/golinq/linq"
)

func TestAnAIThatIsNotFoundIsNotInTheRoom(t *testing.T) {
	t.Parallel()

	// act
	err := AgentReadError(linq.ErrNotFound)

	// assert
	assert.Equal(t, ErrNoAgent, err)
}

func TestAnotherErrorSaysThatTheAIWasRead(t *testing.T) {
	t.Parallel()

	// arrange
	failure := errors.New("the disk is gone")

	// act
	err := AgentReadError(failure)

	// assert
	require.ErrorIs(t, err, failure)
	require.NotErrorIs(t, err, ErrNoAgent)
	assert.EqualError(t, err, "reading the AI: the disk is gone")
}
