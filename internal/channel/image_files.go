package channel

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// mostImageFileBytes is how large an image can be that the server takes.
const mostImageFileBytes = 5 << 20

// imageFileTypes are the images that the server takes. Anything else stays on this machine.
var imageFileTypes = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

var (
	errOutsideFolder = errors.New("only files in the folder of this session can be sent")
	errHiddenFile    = errors.New("a file that is hidden or in a hidden folder can't be sent")
	errLinkInPath    = errors.New("the path goes through a link, or it changed just now. Only the file itself can be sent")
	errNoRegularFile = errors.New("this is no regular file")
	errNoImageFile   = errors.New("only PNG, JPEG, GIF and WebP files can be sent")
	errLargeFile     = fmt.Errorf("the file is larger than %d MB", mostImageFileBytes>>20)
)

// readImageFile returns the content of an image in the folder. The room makes a
// session read files, so it must not get at one that the session's user never meant
// to share.
func readImageFile(folder, path string) ([]byte, error) {
	content, err := readFileInFolder(folder, path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	if !slices.Contains(imageFileTypes, http.DetectContentType(content)) {
		return nil, fmt.Errorf("%s: %w", path, errNoImageFile)
	}

	return content, nil
}

func readFileInFolder(folder, path string) ([]byte, error) {
	names, err := namesInFolder(folder, path)
	if err != nil {
		return nil, err
	}

	file, err := openInFolder(folder, names)
	if err != nil {
		return nil, err
	}

	// A failed close of a file that was read loses nothing.
	defer func() { _ = file.Close() }()

	content, err := io.ReadAll(io.LimitReader(file, mostImageFileBytes+1))
	if err != nil {
		return nil, err
	}

	if len(content) > mostImageFileBytes {
		return nil, errLargeFile
	}

	return content, nil
}

// namesInFolder returns the folders that lead from the folder to the file, and the
// name of the file. It only looks at the path and not at what is there.
func namesInFolder(folder, path string) ([]string, error) {
	path = filepath.Clean(path)
	if filepath.IsAbs(path) {
		path = relativeTo(folder, path)
	}

	if !filepath.IsLocal(path) {
		return nil, errOutsideFolder
	}

	names := strings.Split(path, string(filepath.Separator))
	if slices.ContainsFunc(names, func(name string) bool { return name != "." && strings.HasPrefix(name, ".") }) {
		return nil, errHiddenFile
	}

	return names, nil
}

// relativeTo returns the path as it is seen from the folder. The folder can have two
// names, like /tmp and /private/tmp on a Mac, and a session may use either.
func relativeTo(folder, path string) string {
	relative, err := filepath.Rel(folder, path)
	if err == nil && filepath.IsLocal(relative) {
		return relative
	}

	realFolder, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return path
	}

	relative, err = filepath.Rel(realFolder, path)
	if err != nil {
		return path
	}

	return relative
}

// openInFolder goes from one folder to the next and never through a link. An os.Root
// can't leave its folder, whatever happens on the disk meanwhile. A link inside of the
// folder could still lead to a hidden file, so each step also checks that it opened
// what has that name.
func openInFolder(folder string, names []string) (*os.File, error) {
	current, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}

	defer func() { _ = current.Close() }()

	last := len(names) - 1

	for _, name := range names[:last] {
		next, err := openSubfolder(current, name)
		if err != nil {
			return nil, err
		}

		_ = current.Close()
		current = next
	}

	return openRegularFile(current, names[last])
}

func openSubfolder(parent *os.Root, name string) (*os.Root, error) {
	named, err := parent.Lstat(name)
	if err != nil {
		return nil, err
	}

	subfolder, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}

	opened, err := subfolder.Stat(".")
	if err == nil && !os.SameFile(named, opened) {
		err = errLinkInPath
	}

	if err != nil {
		_ = subfolder.Close()
		return nil, err
	}

	return subfolder, nil
}

func openRegularFile(parent *os.Root, name string) (*os.File, error) {
	named, err := parent.Lstat(name)
	if err != nil {
		return nil, err
	}

	// Opening a named pipe would wait for someone who writes to it.
	switch {
	case named.Mode()&os.ModeSymlink != 0:
		return nil, errLinkInPath
	case !named.Mode().IsRegular():
		return nil, errNoRegularFile
	}

	file, err := parent.Open(name)
	if err != nil {
		return nil, err
	}

	opened, err := file.Stat()
	if err == nil && !os.SameFile(named, opened) {
		err = errLinkInPath
	}

	if err != nil {
		_ = file.Close()
		return nil, err
	}

	return file, nil
}
