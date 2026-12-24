package models

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func pngOf(t *testing.T) []byte {
	t.Helper()

	var file bytes.Buffer
	require.NoError(t, png.Encode(&file, image.NewGray(image.Rect(0, 0, 2, 1))))

	return file.Bytes()
}

func jpegOf(t *testing.T) []byte {
	t.Helper()

	var file bytes.Buffer
	require.NoError(t, jpeg.Encode(&file, image.NewGray(image.Rect(0, 0, 2, 1)), nil))

	return file.Bytes()
}

// jpegOfSize has as many bytes of pixels as it takes for this size.
func jpegOfSize(t *testing.T, size int) []byte {
	t.Helper()

	file := jpegOf(t)
	end := len(file) - 2

	return slices.Concat(file[:end], make([]byte, size-len(file)), file[end:])
}

// jpegThatGrows has a rotation in fewer bytes than the server needs to write it.
func jpegThatGrows(t *testing.T, size int) []byte {
	t.Helper()

	rotation := []byte("\xff\xe1\x00\x1eExif\x00\x00MM\x00*\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00")

	return slices.Insert(jpegOfSize(t, size-len(rotation)), 2, rotation...)
}

func gifOf(t *testing.T) []byte {
	t.Helper()

	var file bytes.Buffer
	require.NoError(t, gif.Encode(&file, image.NewPaletted(image.Rect(0, 0, 2, 1), color.Palette{color.Black, color.White}), nil))

	return file.Bytes()
}

func webpOf(t *testing.T) []byte {
	t.Helper()

	file, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	require.NoError(t, err)

	return file
}

// pngClaiming is a small PNG whose header says that the image has this size.
func pngClaiming(t *testing.T, width, height uint32) []byte {
	t.Helper()

	// The header follows the signature of 8 bytes, its length and its name.
	file := pngOf(t)
	binary.BigEndian.PutUint32(file[16:], width)
	binary.BigEndian.PutUint32(file[20:], height)
	binary.BigEndian.PutUint32(file[29:], crc32.ChecksumIEEE(file[12:29]))

	return file
}

func TestAnImageIsWhatItsContentIs(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		content []byte
		want    string
	}{
		{pngOf(t), "image/png"},
		{jpegOf(t), "image/jpeg"},
		{gifOf(t), "image/gif"},
		{webpOf(t), "image/webp"},
		{pngClaiming(t, 8000, 3125), "image/png"},
		{jpegOfSize(t, MostImageBytes), "image/jpeg"},
	} {
		// act
		parsed, err := ParseImage(test.content, "  the error dialog ")

		// assert
		require.NoError(t, err, test.want)
		assert.Equal(t, test.want, parsed.ContentType)
		assert.Equal(t, "the error dialog", parsed.Description)
		assert.Equal(t, test.content, parsed.Content)
	}
}

func TestWhatIsNoSafeImageIsRefused(t *testing.T) {
	t.Parallel()

	// The size of the first frame is in its descriptor, after the header of 13 bytes,
	// the two colours and the separator.
	gifWithLargerFrame := gifOf(t)
	frame := bytes.IndexByte(gifWithLargerFrame[19:], ',') + 19
	binary.LittleEndian.PutUint16(gifWithLargerFrame[frame+5:], 60_000)

	for name, content := range map[string][]byte{
		"nothing":                     {},
		"text":                        []byte("hello"),
		"an SVG":                      []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
		"a web page":                  []byte("<!DOCTYPE html><script>alert(1)</script>"),
		"a page after a PNG's start":  append(slices.Clone(pngOf(t)[:8]), "<script>alert(1)</script>"...),
		"a PDF":                       []byte("%PDF-1.7"),
		"a BMP":                       []byte("BM\x00\x00\x00\x00\x00\x00\x00\x00"),
		"half a header":               pngOf(t)[:20],
		"too large":                   jpegOfSize(t, MostImageBytes+1),
		"too large before cleaning":   append(pngOf(t), make([]byte, MostImageBytes)...),
		"too large after cleaning":    jpegThatGrows(t, MostImageBytes),
		"a PNG without its end":       pngOf(t)[:len(pngOf(t))-12],
		"a JPEG without its end":      jpegOf(t)[:len(jpegOf(t))-2],
		"too wide":                    pngClaiming(t, 8001, 1),
		"too high":                    pngClaiming(t, 1, 8001),
		"too many pixels":             pngClaiming(t, 5001, 5000),
		"as many pixels as there are": pngClaiming(t, 1<<31-1, 1<<31-1),
		"a GIF with a larger frame":   gifWithLargerFrame,
		"a GIF without a frame":       gifOf(t)[:19],
	} {
		// act
		_, err := ParseImage(content, "")

		// assert
		require.ErrorIs(t, err, ErrBadImage, name)
	}
}

func TestAnImageDoesNotSayWhereItWasTaken(t *testing.T) {
	t.Parallel()

	// arrange
	photo := slices.Insert(jpegOf(t), 2, []byte("\xff\xfe\x00\x0952N 13E")...)

	// act
	parsed, err := ParseImage(photo, "")

	// assert
	require.NoError(t, err)
	assert.Equal(t, jpegOf(t), parsed.Content)
}

func TestADescriptionHasALimit(t *testing.T) {
	t.Parallel()

	// act
	_, errAtLimit := ParseImage(pngOf(t), strings.Repeat("ü", LongestImageDescription))
	_, errOverLimit := ParseImage(pngOf(t), strings.Repeat("ü", LongestImageDescription+1))

	// assert
	require.NoError(t, errAtLimit)
	require.ErrorIs(t, errOverLimit, ErrBadImage)
}
