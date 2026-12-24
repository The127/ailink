package imagefile

import (
	"encoding/binary"
	"hash/crc32"
)

const (
	pngSignature = "\x89PNG\r\n\x1a\n"

	// What a PNG chunk has around its data: the length and the name before it, and
	// the checksum after it.
	pngChunkStart = 8
	pngChunkEnd   = 4
)

func cleanPNG(content []byte) ([]byte, error) {
	cleaned := make([]byte, 0, len(content))
	cleaned = append(cleaned, pngSignature...)
	rest := content[len(cleaned):]
	hasPixels, hasExif := false, false

	for {
		var (
			chunk []byte
			err   error
		)

		chunk, rest, err = cutPNGChunk(rest)
		if err != nil {
			return nil, err
		}

		switch name := string(chunk[4:pngChunkStart]); name {
		case "IEND":
			if !hasPixels {
				return nil, ErrBroken
			}

			return append(cleaned, chunk...), nil
		case "IDAT":
			hasPixels = true

			cleaned = append(cleaned, chunk...)
		case "IHDR", "PLTE", "tRNS",
			"cHRM", "gAMA", "iCCP", "sBIT", "sRGB", "cICP", "mDCV", "cLLI", // the colors
			"pHYs",                 // the shape of a pixel
			"acTL", "fcTL", "fdAT": // the animation
			cleaned = append(cleaned, chunk...)
		case "eXIf":
			if hasExif {
				continue
			}

			hasExif = true

			if kept := rotationOnly(chunk[pngChunkStart : len(chunk)-pngChunkEnd]); kept != nil {
				cleaned = appendPNGChunk(cleaned, name, kept)
			}
		default:
			// A capital first letter means that the picture can't be shown without it.
			if name[0] >= 'A' && name[0] <= 'Z' {
				return nil, ErrBroken
			}
		}
	}
}

// cutPNGChunk returns a chunk with everything around its data.
func cutPNGChunk(content []byte) (chunk, rest []byte, err error) {
	start, afterStart, err := cut(content, pngChunkStart)
	if err != nil {
		return nil, nil, err
	}

	data, afterData, err := cut(afterStart, int(binary.BigEndian.Uint32(start)))
	if err != nil {
		return nil, nil, err
	}

	checksum, rest, err := cut(afterData, pngChunkEnd)
	if err != nil {
		return nil, nil, err
	}

	chunk = content[:pngChunkStart+len(data)+pngChunkEnd]
	if crc32.ChecksumIEEE(chunk[4:pngChunkStart+len(data)]) != binary.BigEndian.Uint32(checksum) {
		return nil, nil, ErrBroken
	}

	return chunk, rest, nil
}

func appendPNGChunk(cleaned []byte, name string, data []byte) []byte {
	cleaned = binary.BigEndian.AppendUint32(cleaned, uint32(len(data))) //nolint:gosec // It is only called with a rotation.
	named := len(cleaned)
	cleaned = append(append(cleaned, name...), data...)

	return binary.BigEndian.AppendUint32(cleaned, crc32.ChecksumIEEE(cleaned[named:]))
}
