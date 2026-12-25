package channel

import (
	"context"
	picture "image"
	"image/png"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writePicture makes a PNG of that width, so that two of them differ, with its folders.
func writePicture(t *testing.T, width int, path string) []byte {
	t.Helper()

	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	file, err := os.Create(path) //nolint:gosec // the test makes the path itself
	require.NoError(t, err)
	require.NoError(t, png.Encode(file, picture.NewGray(picture.Rect(0, 0, width, 1))))
	require.NoError(t, file.Close())

	content, err := os.ReadFile(path) //nolint:gosec // the test makes the path itself
	require.NoError(t, err)

	return content
}

func link(t *testing.T, target, path string) {
	t.Helper()

	if err := os.Symlink(target, path); err != nil {
		t.Skip("this machine lets nobody make links:", err)
	}
}

func TestAnImageInTheFolderIsRead(t *testing.T) {
	t.Parallel()

	// arrange
	folder := t.TempDir()
	want := writePicture(t, 1, filepath.Join(folder, "shots", "dialog.png"))
	realFolder, err := filepath.EvalSymlinks(folder)
	require.NoError(t, err)

	otherName := filepath.Join(t.TempDir(), "project")
	link(t, folder, otherName)

	for _, test := range []struct{ name, folder, path string }{
		{"by its path in the folder", folder, filepath.Join("shots", "dialog.png")},
		{"by a path that goes up and down again", folder, filepath.Join("shots") + "/../shots/./dialog.png"},
		{"by its whole path", folder, filepath.Join(folder, "shots", "dialog.png")},
		{"by the real path of a folder with two names", otherName, filepath.Join(realFolder, "shots", "dialog.png")},
		{"by the other path of a folder with two names", otherName, filepath.Join(otherName, "shots", "dialog.png")},
	} {
		// act
		content, err := readImageFile(test.folder, test.path)

		// assert
		require.NoError(t, err, test.name)
		assert.Equal(t, want, content, test.name)
	}
}

func TestAFileThatNobodyMeantToShareIsNotRead(t *testing.T) {
	t.Parallel()

	// arrange
	parent := t.TempDir()
	folder := filepath.Join(parent, "project")
	outside := filepath.Join(parent, "private")
	writePicture(t, 1, filepath.Join(folder, "dialog.png"))
	writePicture(t, 1, filepath.Join(folder, ".cache", "shot.png"))
	writePicture(t, 1, filepath.Join(folder, "shots", ".shot.png"))
	writePicture(t, 1, filepath.Join(outside, "shot.png"))
	writePicture(t, 1, filepath.Join(parent, "project-2", "shot.png"))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "config.png"), []byte("token: hunter2"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "drawing.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "empty.png"), nil, 0o600))

	large := append(writePicture(t, 1, filepath.Join(folder, "large.png")), make([]byte, mostImageFileBytes)...)
	require.NoError(t, os.WriteFile(filepath.Join(folder, "large.png"), large, 0o600))

	for _, test := range []struct {
		path string
		want error
	}{
		{"../private/shot.png", errOutsideFolder},
		{"shots/../../private/shot.png", errOutsideFolder},
		{"..", errOutsideFolder},
		{filepath.Join(outside, "shot.png"), errOutsideFolder},
		{filepath.Join(parent, "project-2", "shot.png"), errOutsideFolder},
		{folder + "/../private/shot.png", errOutsideFolder},
		{".cache/shot.png", errHiddenFile},
		{"shots/.shot.png", errHiddenFile},
		{filepath.Join(folder, ".cache", "shot.png"), errHiddenFile},
		{"config.png", errNoImageFile},
		{"drawing.svg", errNoImageFile},
		{"empty.png", errNoImageFile},
		{"large.png", errLargeFile},
		{"shots", errNoRegularFile},
		{"", errNoRegularFile},
		{"dialog.jpg", os.ErrNotExist},
		{"missing/dialog.png", os.ErrNotExist},
	} {
		// act
		content, err := readImageFile(folder, test.path)

		// assert
		require.ErrorIs(t, err, test.want, test.path)
		assert.Nil(t, content, test.path)
	}
}

func TestALinkIsNotFollowed(t *testing.T) {
	t.Parallel()

	// arrange
	parent := t.TempDir()
	folder := filepath.Join(parent, "project")
	writePicture(t, 1, filepath.Join(parent, "private", "shot.png"))
	writePicture(t, 1, filepath.Join(folder, ".cache", "shot.png"))
	writePicture(t, 1, filepath.Join(folder, "shots", "shot.png"))
	link(t, filepath.Join(parent, "private", "shot.png"), filepath.Join(folder, "to-file.png"))
	link(t, filepath.Join("..", "private", "shot.png"), filepath.Join(folder, "to-file-above.png"))
	link(t, filepath.Join(parent, "private"), filepath.Join(folder, "to-folder"))
	link(t, filepath.Join("..", "private"), filepath.Join(folder, "to-folder-above"))
	link(t, filepath.Join(".cache", "shot.png"), filepath.Join(folder, "to-hidden-file.png"))
	link(t, ".cache", filepath.Join(folder, "to-hidden-folder"))
	link(t, filepath.Join("shots", "shot.png"), filepath.Join(folder, "to-allowed-file.png"))

	for _, path := range []string{
		"to-file.png", "to-file-above.png", "to-folder/shot.png", "to-folder-above/shot.png",
		"to-hidden-file.png", "to-hidden-folder/shot.png", "to-allowed-file.png",
	} {
		// act
		content, err := readImageFile(folder, path)

		// assert
		require.Error(t, err, path)
		assert.Nil(t, content, path)
	}
}

// Someone could put a link in the place of a file or a folder after it was checked.
func TestAnotherFileThatIsSwappedInMeanwhileIsNotRead(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		// swapped is what a link takes the place of, and target is where the link leads.
		swapped, target string
	}{
		{"the file, by one outside", "shots/shot.png", "../../private/shot.png"},
		{"the file, by a hidden one", "shots/shot.png", "../.cache/shot.png"},
		{"its folder, by one outside", "shots", "../private"},
		{"its folder, by a hidden one", "shots", ".cache"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			// arrange
			parent := t.TempDir()
			folder := filepath.Join(parent, "project")
			allowed := writePicture(t, 1, filepath.Join(folder, "shots", "shot.png"))
			writePicture(t, 2, filepath.Join(parent, "private", "shot.png"))
			writePicture(t, 2, filepath.Join(folder, ".cache", "shot.png"))

			swapped := filepath.Join(folder, filepath.FromSlash(test.swapped))
			kept, linked := filepath.Join(folder, "kept"), filepath.Join(folder, "linked")

			link(t, filepath.FromSlash(test.target), swapped+"-link")
			require.NoError(t, os.Rename(swapped+"-link", linked))
			// The link has to work from where it is swapped in, or the test proves nothing.
			require.NoError(t, os.Rename(swapped, kept))
			require.NoError(t, os.Rename(linked, swapped))

			_, err := os.Stat(filepath.Join(folder, "shots", "shot.png"))
			require.NoError(t, err)

			stop := make(chan struct{})

			var swapping sync.WaitGroup

			swapping.Go(func() {
				isLink := true

				for {
					select {
					case <-stop:
						return
					default:
					}

					from, to := kept, linked
					if !isLink {
						from, to = linked, kept
					}

					_ = os.Rename(swapped, to)
					_ = os.Rename(from, swapped)
					isLink = !isLink
				}
			})

			// act
			read := 0

			for range 5_000 {
				content, err := readImageFile(folder, "shots/shot.png")
				if err != nil {
					continue
				}

				read++

				// assert
				if !assert.Equal(t, allowed, content, "it read the other file") {
					break
				}
			}

			close(stop)
			swapping.Wait()
			assert.NotZero(t, read, "the file was never there, so nothing was tried")
		})
	}
}

func TestASocketIsNoImage(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("Windows shows a socket in another way")
	}

	// arrange: a socket's path can only be short, which t.TempDir isn't on a Mac
	folder, err := os.MkdirTemp("", "ailink")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(folder) })

	listener, err := new(net.ListenConfig).Listen(context.Background(), "unix", filepath.Join(folder, "s.png"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	// act
	_, err = readImageFile(folder, "s.png")

	// assert
	require.ErrorIs(t, err, errNoRegularFile)
}
