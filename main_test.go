package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheProgramPrintsTheVersionOfTheLastRelease(t *testing.T) {
	t.Parallel()

	// arrange
	released, err := os.ReadFile("plugin/launch/VERSION")
	require.NoError(t, err)

	var output bytes.Buffer

	// act
	err = run(t.Context(), []string{"version"}, &output)

	// assert
	require.NoError(t, err)
	assert.Equal(t, strings.TrimSpace(string(released))+"\n", output.String())

	_, err = semver.StrictNewVersion(strings.TrimSpace(output.String()))
	assert.NoError(t, err, "the server has to be able to read it")
}
