package api

import (
	"ailink/internal/server/queries"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestALongPollReturnsAFailure(t *testing.T) {
	t.Parallel()

	// arrange
	failure := errors.New("the disk is gone")
	mediator := mediatorAnswering[queries.WaitMessages](queries.WaitMessagesResult{}, failure)

	// act
	_, err := longPoll[queries.WaitMessagesResult](t.Context(), mediator, queries.WaitMessages{})

	// assert
	require.ErrorIs(t, err, failure)
}
