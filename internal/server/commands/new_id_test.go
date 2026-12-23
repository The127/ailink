package commands

import (
	"errors"
	"testing"
	"testing/iotest"

	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnIDIsAUUIDOfVersion7(t *testing.T) {
	t.Parallel()

	// act
	id, err := newID(uuid.NewGen(), "the room")

	// assert
	require.NoError(t, err)
	assert.Equal(t, uuid.V7, id.Version())
}

func TestAFailedIDSaysWhatItWasFor(t *testing.T) {
	t.Parallel()

	// arrange
	noRandomness := errors.New("no randomness")
	idGenerator := uuid.NewGenWithOptions(uuid.WithRandomReader(iotest.ErrReader(noRandomness)))

	// act
	_, err := newID(idGenerator, "the room")

	// assert
	require.ErrorIs(t, err, noRandomness)
	assert.ErrorContains(t, err, "making an ID for the room")
}
