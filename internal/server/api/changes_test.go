package api

import (
	"ailink/internal/server/queries"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheMarkStaysWhenNothingChangedInTime(t *testing.T) {
	t.Parallel()

	// arrange
	mediator := mediatorAnswering[queries.WaitChanges](queries.WaitChangesResult{}, context.DeadlineExceeded)
	apiServer := server{config: Config{Mediator: mediator}}

	// act
	changes, err := apiServer.waitForChanges(t.Context(), &waitForChangesInput{Mark: "abc-1"})

	// assert
	require.NoError(t, err)
	assert.Equal(t, "abc-1", changes.Mark)
	assert.Equal(t, []string{}, changes.Lists)
}
