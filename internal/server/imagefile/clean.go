// Package imagefile removes from an image file what isn't needed to show the
// picture, like where, when and with what a photo was taken. It keeps the parts
// it knows and drops the rest, so a part it doesn't know can't give anything away.
// It never decodes the picture, so the picture stays as it is.
package imagefile

import (
	"bytes"
	"errors"
)

// ErrBroken says that a file is no PNG, JPEG, GIF or WebP, or that it is broken.
var ErrBroken = errors.New("the file is no image that can be cleaned")

// Clean returns the file without the details that its picture doesn't need. The
// rotation, the color profile and the animation stay, and content isn't changed.
func Clean(content []byte) ([]byte, error) {
	switch {
	case bytes.HasPrefix(content, []byte(pngSignature)):
		return cleanPNG(content)
	case bytes.HasPrefix(content, []byte{markerStart, jpegStartOfImage}):
		return cleanJPEG(content)
	case bytes.HasPrefix(content, []byte("GIF87a")), bytes.HasPrefix(content, []byte("GIF89a")):
		return cleanGIF(content)
	case bytes.HasPrefix(content, []byte("RIFF")):
		return cleanWebP(content)
	default:
		return nil, ErrBroken
	}
}

// cut splits content after length bytes. The length usually comes from the file,
// so it can be anything.
func cut(content []byte, length int) (part, rest []byte, err error) {
	if length < 0 || length > len(content) {
		return nil, nil, ErrBroken
	}

	return content[:length], content[length:], nil
}
