package server

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var builtApp = fstest.MapFS{"index.html": {Data: []byte("the built-in app")}}

func TestTheProgramServesItsOwnAppWithoutAFolder(t *testing.T) {
	t.Parallel()

	// act
	app, err := browserApp("", builtApp)

	// assert
	require.NoError(t, err)

	page, err := fs.ReadFile(app, "index.html")
	require.NoError(t, err)
	assert.Equal(t, "the built-in app", string(page))
}

func TestAFolderReplacesTheBuiltInApp(t *testing.T) {
	t.Parallel()

	// arrange
	folder := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(folder, "index.html"), []byte("my app"), 0o600))

	// act
	app, err := browserApp(folder, builtApp)

	// assert
	require.NoError(t, err)

	page, err := fs.ReadFile(app, "index.html")
	require.NoError(t, err)
	assert.Equal(t, "my app", string(page))
}

func TestAProgramWithoutAnAppNeedsAFolder(t *testing.T) {
	t.Parallel()

	// act
	_, err := browserApp("", nil)

	// assert
	require.ErrorContains(t, err, "AILINK__UI__DIR")
}
