package imagefile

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
	"golang.org/x/image/webp"
)

// details is what a file must not say anymore.
const details = "52.5N 13.4E, 2026-12-24, a phone"

// sideways is Exif data that says only that the image is rotated.
const sideways = "MM\x00*\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\x00\x00\x00\x00"

// photoExif is what a phone writes: the device, a rotation, the place and a preview.
func photoExif(order binary.AppendByteOrder, orientation uint16) []byte {
	const (
		makeTag, gpsTag, latitudeTag   = 0x010f, 0x8825, 0x0002
		previewTag, previewLengthTag   = 0x0201, 0x0202
		asciiType, longType            = 2, 4
		directoryStart, directoryEntry = 8, 12
		placeAt                        = directoryStart + 2 + 3*directoryEntry + 4
		previewDirectoryAt             = placeAt + 2 + directoryEntry + 4
		detailsAt                      = previewDirectoryAt + 2 + 2*directoryEntry + 4
	)

	exif := []byte("II*\x00")
	if order.AppendUint16(nil, 1)[1] == 1 {
		exif = []byte("MM\x00*")
	}

	entry := func(tag, kind uint16, count, value uint32) {
		exif = order.AppendUint16(exif, tag)
		exif = order.AppendUint16(exif, kind)
		exif = order.AppendUint32(exif, count)
		exif = order.AppendUint32(exif, value)
	}

	exif = order.AppendUint32(exif, directoryStart)
	exif = order.AppendUint16(exif, 3)

	entry(makeTag, asciiType, uint32(len(details)), detailsAt)

	exif = order.AppendUint16(exif, orientationTag)
	exif = order.AppendUint16(exif, shortType)
	exif = order.AppendUint32(exif, 1)
	exif = order.AppendUint16(exif, orientation)
	exif = order.AppendUint16(exif, 0)

	entry(gpsTag, longType, 1, placeAt)

	exif = order.AppendUint32(exif, previewDirectoryAt)

	exif = order.AppendUint16(exif, 1)

	entry(latitudeTag, asciiType, uint32(len(details)), detailsAt)

	exif = order.AppendUint32(exif, 0)

	exif = order.AppendUint16(exif, 2)

	entry(previewTag, longType, 1, detailsAt)
	entry(previewLengthTag, longType, 1, uint32(len(details)))

	exif = order.AppendUint32(exif, 0)

	return append(exif, details...)
}

func segment(marker byte, data string) string {
	return string(appendJPEGSegment(nil, marker, []byte(data)))
}

func chunk(name, data string) string {
	return string(appendPNGChunk(nil, name, []byte(data)))
}

func webpChunk(name, data string) string {
	return string(appendWebPChunk(nil, name, []byte(data)))
}

func webpFile(chunks ...string) string {
	all := "WEBP" + strings.Join(chunks, "")
	return "RIFF" + string(binary.LittleEndian.AppendUint32(nil, uint32(len(all)))) + all //nolint:gosec // Test files are small.
}

func picture() *image.Paletted {
	colors := image.NewPaletted(image.Rect(0, 0, 9, 5), color.Palette{color.Black, color.White, color.RGBA{R: 200, A: 255}})
	for index := range colors.Pix {
		colors.Pix[index] = uint8(index % 3)
	}

	return colors
}

func jpegFile(t testing.TB) string {
	t.Helper()

	var file bytes.Buffer
	require.NoError(t, jpeg.Encode(&file, picture(), nil))

	return file.String()
}

func pngFile(t testing.TB) string {
	t.Helper()

	var file bytes.Buffer
	require.NoError(t, png.Encode(&file, picture()))

	return file.String()
}

func gifFile(t testing.TB) string {
	t.Helper()

	var file bytes.Buffer
	require.NoError(t, gif.EncodeAll(&file, &gif.GIF{Image: []*image.Paletted{picture(), picture()}, Delay: []int{5, 7}}))

	return file.String()
}

// webpPixels is the VP8L data of an image with 1 x 1 pixels.
func webpPixels(t testing.TB) string {
	t.Helper()

	file, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	require.NoError(t, err)

	return string(file[20:33])
}

// dirtyAndClean returns for each format a file with everything it can hold, and
// what has to be left of it.
func dirtyAndClean(t testing.TB) map[string][2]string {
	t.Helper()

	exif := string(photoExif(binary.LittleEndian, 6))
	profile := "a color profile"

	jpegPixels := jpegFile(t)[2:]
	jfif := "JFIF\x00\x01\x02\x01\x00\x48\x00\x48"
	iccSegment := segment(0xe2, "ICC_PROFILE\x00\x01\x01"+profile)
	jpegScan := strings.Index(jpegPixels, "\xff\xda")

	pngPixels := pngFile(t)
	pngHeader, pngRest := pngPixels[:33], pngPixels[33:]
	pngEnd := pngRest[len(pngRest)-12:]
	pngBeforeEnd := pngRest[:len(pngRest)-12]
	pngKept := chunk("iCCP", "name\x00\x00"+profile) + chunk("pHYs", "\x00\x00\x00\x01\x00\x00\x00\x01\x00") +
		chunk("acTL", "\x00\x00\x00\x01\x00\x00\x00\x00")

	gifPixels := gifFile(t)
	// The encoder writes how often it repeats right after the header and the colors.
	gifStart := strings.Index(gifPixels, "\x21\xff\x0bNETSCAPE2.0")
	gifExtensions := "\x21\xfe\x20" + details + "\x00" + "\x21\xff\x0bXMP DataXMP\x20" + details + "\x00" + "\x21\x01\x0c" + strings.Repeat("\x00", 12) + "\x20" + details + "\x00"
	gifProfile := "\x21\xff\x0bICCRGBG1012\x0f" + profile + "\x00"

	size := "\x00\x00\x00\x00\x00\x00"
	pixels := webpChunk("VP8L", webpPixels(t))
	frame := size + size + "\x05\x00\x00\x00"

	return map[string][2]string{
		"JPEG": {
			"\xff\xd8" + segment(0xe0, jfif+"\x01\x01"+details[:3]) + segment(0xe0, "JFXX\x00\x10"+details) +
				segment(0xe1, "Exif\x00\x00"+exif) + segment(0xe1, "http://ns.adobe.com/xap/1.0/\x00"+details) +
				iccSegment + segment(0xe2, "MPF\x00"+details) + segment(0xed, "Photoshop 3.0\x00"+details) +
				segment(0xe7, details) + segment(0xfe, details) + segment(0xee, "Adobe\x00\x64\x00\x00\x00\x00\x01"+details) +
				details + jpegPixels[:jpegScan] + segment(0xfe, details) + jpegPixels[jpegScan:] + details,
			"\xff\xd8" + segment(0xe0, jfif+"\x00\x00") + segment(0xe1, "Exif\x00\x00"+sideways) +
				iccSegment + segment(0xee, "Adobe\x00\x64\x00\x00\x00\x00\x01") + jpegPixels,
		},
		"PNG": {
			pngHeader + chunk("tEXt", "Comment\x00"+details) + chunk("zTXt", details) + chunk("iTXt", "XML:com.adobe.xmp\x00"+details) +
				chunk("tIME", details) + chunk("eXIf", exif) + chunk("prVt", details) + pngKept + pngBeforeEnd + chunk("tEXt", details) + pngEnd + details,
			pngHeader + chunk("eXIf", sideways) + pngKept + pngBeforeEnd + pngEnd,
		},
		"GIF": {
			gifPixels[:gifStart] + gifExtensions + gifProfile + gifPixels[gifStart:len(gifPixels)-1] + gifExtensions + ";" + details,
			gifPixels[:gifStart] + gifProfile + gifPixels[gifStart:],
		},
		"WebP": {
			webpFile(webpChunk("VP8X", "\x2c\x01\x02\x03"+size), webpChunk("ICCP", profile), pixels,
				webpChunk("EXIF", exif), webpChunk("XMP ", details), webpChunk("PRIV", details)) + details,
			webpFile(webpChunk("VP8X", "\x28\x00\x00\x00"+size), webpChunk("ICCP", profile), pixels, webpChunk("EXIF", sideways)),
		},
		"WebP with the prefix of a JPEG": {
			webpFile(webpChunk("VP8X", "\x08\x00\x00\x00"+size), pixels, webpChunk("EXIF", "Exif\x00\x00"+exif)),
			webpFile(webpChunk("VP8X", "\x08\x00\x00\x00"+size), pixels, webpChunk("EXIF", sideways)),
		},
		"animated WebP": {
			webpFile(webpChunk("VP8X", "\x06\x00\x00\x00"+size), webpChunk("ANIM", "\x00\x00\x00\x00\x03\x00"),
				webpChunk("ANMF", frame+webpChunk("PRIV", details)+pixels+webpChunk("XMP ", details)), webpChunk("ANMF", frame+pixels), webpChunk("XMP ", details)),
			webpFile(webpChunk("VP8X", "\x02\x00\x00\x00"+size), webpChunk("ANIM", "\x00\x00\x00\x00\x03\x00"),
				webpChunk("ANMF", frame+pixels), webpChunk("ANMF", frame+pixels)),
		},
	}
}

func TestOnlyWhatThePictureNeedsIsLeft(t *testing.T) {
	t.Parallel()

	for name, files := range dirtyAndClean(t) {
		sent := []byte(files[0])
		require.Contains(t, files[0], details, name)

		// act
		cleaned, err := Clean(sent)

		// assert
		require.NoError(t, err, name)
		assert.Equal(t, files[1], string(cleaned), name)
		assert.NotContains(t, string(cleaned), details[:3], name)
		assert.Equal(t, files[0], string(sent), name)
	}
}

func TestWhatIsCleanStaysAsItIs(t *testing.T) {
	t.Parallel()

	for name, files := range dirtyAndClean(t) {
		// act
		cleaned, err := Clean([]byte(files[1]))

		// assert
		require.NoError(t, err, name)
		assert.Equal(t, files[1], string(cleaned), name)
	}
}

func TestThePixelsAndTheAnimationStay(t *testing.T) {
	t.Parallel()

	files := dirtyAndClean(t)

	for name, decode := range map[string]func(file []byte) (any, error){
		"JPEG": func(file []byte) (any, error) { return jpeg.Decode(bytes.NewReader(file)) },
		"PNG":  func(file []byte) (any, error) { return png.Decode(bytes.NewReader(file)) },
		"GIF":  func(file []byte) (any, error) { return gif.DecodeAll(bytes.NewReader(file)) },
		"WebP": func(file []byte) (any, error) { return webp.Decode(bytes.NewReader(file)) },
	} {
		// arrange
		before, err := decode([]byte(files[name][0]))
		require.NoError(t, err, name)

		// act
		cleaned, err := Clean([]byte(files[name][0]))

		// assert
		require.NoError(t, err, name)

		after, err := decode(cleaned)
		require.NoError(t, err, name)
		assert.Equal(t, before, after, name)
	}
}

func TestEveryRotationStays(t *testing.T) {
	t.Parallel()

	for orientation := range uint16(11) {
		for _, order := range []binary.AppendByteOrder{binary.LittleEndian, binary.BigEndian} {
			// act
			kept := rotationOnly(photoExif(order, orientation))

			// assert
			if orientation < 2 || orientation > 8 {
				assert.Nil(t, kept, "%d", orientation)
				continue
			}

			assert.Equal(t, strings.Replace(sideways, "\x06", string(rune(orientation)), 1), string(kept))
		}
	}
}

func TestBrokenExifIsDropped(t *testing.T) {
	t.Parallel()

	for name, exif := range map[string]string{
		"nothing":                  "",
		"half a header":            sideways[:6],
		"no byte order":            "XX" + sideways[2:],
		"a directory far away":     "MM\x00*\xff\xff\xff\xff" + sideways[8:],
		"a directory at the end":   "MM\x00*\x00\x00\x00\x1a" + sideways[8:],
		"more entries than bytes":  "MM\x00*\x00\x00\x00\x08\xff\xff\x01\x0f" + sideways[12:],
		"a rotation that is text":  strings.Replace(sideways, "\x01\x12\x00\x03", "\x01\x12\x00\x02", 1),
		"more than one rotation":   strings.Replace(sideways, "\x00\x00\x00\x01\x00\x06", "\x00\x00\x00\x02\x00\x06", 1),
		"half an entry":            sideways[:20],
		"no rotation in the entry": strings.Replace(sideways, "\x01\x12", "\x01\x0f", 1),
	} {
		// act
		kept := rotationOnly([]byte(exif))

		// assert
		assert.Nil(t, kept, name)
	}
}

func TestABrokenFileIsRefused(t *testing.T) {
	t.Parallel()

	wrongChecksum := []byte(pngFile(t))
	wrongChecksum[40]++

	header := gifFile(t)[:13]
	pixels := webpChunk("VP8L", webpPixels(t))

	for name, file := range map[string]string{
		"nothing":                        "",
		"text":                           "hello",
		"a JPEG without pixels":          "\xff\xd8\xff\xd9",
		"a JPEG with an unknown part":    "\xff\xd8" + segment(0xf0, details) + jpegFile(t)[2:],
		"a JPEG segment of 1 byte":       "\xff\xd8\xff\xe0\x00\x01" + jpegFile(t)[2:],
		"a JPEG segment that is too big": "\xff\xd8\xff\xe0\xff\xff",
		"a PNG without pixels":           pngFile(t)[:33] + chunk("IEND", ""),
		"a PNG with a wrong checksum":    string(wrongChecksum),
		"a PNG with an unknown need":     pngFile(t)[:33] + chunk("NEED", "") + pngFile(t)[33:],
		"a PNG chunk that is too big":    pngFile(t)[:33] + "\xff\xff\xff\xfftEXt",
		"a GIF without a frame":          header[:10] + "\x00\x00\x00;",
		"a GIF with an unknown block":    header[:10] + "\x00\x00\x00\x00;",
		"a GIF with odd frame controls":  header[:10] + "\x00\x00\x00\x21\xf9\x01\x00\x00" + gifFile(t)[13:],
		"a WebP without pixels":          webpFile(webpChunk("ICCP", "")),
		"a WebP of another kind":         strings.Replace(webpFile(pixels), "WEBP", "WAVE", 1),
		"a WebP with a length of 0":      "RIFF\x00\x00\x00\x00WEBP" + pixels,
		"a WebP chunk that is too big":   webpFile(pixels, "XMP \xff\xff\xff\xff"),
		"a WebP chunk without its fill":  webpFile(pixels[:len(pixels)-1]),
		"a WebP with short features":     webpFile(webpChunk("VP8X", "\x00"), pixels),
		"a WebP with features twice":     webpFile(webpChunk("VP8X", "0123456789"), webpChunk("VP8X", "0123456789"), pixels),
		"a WebP with half a frame":       webpFile(webpChunk("ANMF", "\x00")),
	} {
		// act
		_, err := Clean([]byte(file))

		// assert
		require.ErrorIs(t, err, ErrBroken, name)
	}
}

func TestAFileThatEndsEarlyIsRefused(t *testing.T) {
	t.Parallel()

	for name, files := range dirtyAndClean(t) {
		for length := range len(files[1]) {
			// act
			_, err := Clean([]byte(files[1][:length]))

			// assert
			require.ErrorIs(t, err, ErrBroken, "%s with %d bytes", name, length)
		}
	}
}

func FuzzClean(f *testing.F) {
	for _, files := range dirtyAndClean(f) {
		f.Add([]byte(files[0]))
	}

	f.Fuzz(func(t *testing.T, content []byte) {
		// The fuzzer rarely finds a right checksum by itself.
		content = withRightChecksums(content)
		sent := slices.Clone(content)

		cleaned, err := Clean(content)

		require.Equal(t, sent, content)

		if err != nil {
			require.ErrorIs(t, err, ErrBroken)
			return
		}

		// Only the rotation is written anew, and it can lack its last 4 bytes.
		require.LessOrEqual(t, len(cleaned), len(content)+4)

		again, err := Clean(cleaned)
		require.NoError(t, err)
		require.Equal(t, cleaned, again)
	})
}

func withRightChecksums(content []byte) []byte {
	if !bytes.HasPrefix(content, []byte(pngSignature)) {
		return content
	}

	content = slices.Clone(content)

	for rest := content[len(pngSignature):]; len(rest) >= 12; {
		length := int(binary.BigEndian.Uint32(rest))
		if length > len(rest)-12 {
			break
		}

		binary.BigEndian.PutUint32(rest[8+length:], crc32.ChecksumIEEE(rest[4:8+length]))
		rest = rest[12+length:]
	}

	return content
}
