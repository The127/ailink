package imagefile

import (
	"bytes"
	"encoding/binary"
)

const (
	webpHeaderLength = 12
	// A chunk starts with its name and the length of its data.
	webpChunkStart = 8

	webpFeaturesLength = 10
	// The features are flags in the first byte.
	webpHasExif      = 0x08
	webpKeptFeatures = 0x20 | 0x10 | 0x02 // the color profile, transparency and the animation

	// The place, size and duration of a frame come before its chunks.
	webpFrameStart = 16
)

func cleanWebP(content []byte) ([]byte, error) {
	header, afterHeader, err := cut(content, webpHeaderLength)
	if err != nil || string(header[8:]) != "WEBP" {
		return nil, ErrBroken
	}

	// The length in the header counts the word WEBP too.
	chunks, _, err := cut(afterHeader, int(binary.LittleEndian.Uint32(header[4:]))-4)
	if err != nil {
		return nil, err
	}

	cleaned := append(make([]byte, 0, len(content)), header...)
	hasPixels, hasExif := false, false
	featuresAt := 0

	var rotation []byte

	for len(chunks) > 0 {
		var (
			name string
			data []byte
		)

		name, data, chunks, err = cutWebPChunk(chunks)
		if err != nil {
			return nil, err
		}

		switch name {
		case "VP8X":
			if len(data) != webpFeaturesLength || featuresAt != 0 {
				return nil, ErrBroken
			}

			featuresAt = len(cleaned) + webpChunkStart
			// The 3 bytes after the flags are reserved.
			cleaned = appendWebPChunk(cleaned, name, append([]byte{data[0] & webpKeptFeatures, 0, 0, 0}, data[4:]...))
		case "ANMF":
			hasPixels = true

			frame, err := cleanWebPFrame(data)
			if err != nil {
				return nil, err
			}

			cleaned = appendWebPChunk(cleaned, name, frame)
		case "VP8 ", "VP8L":
			hasPixels = true
			cleaned = appendWebPChunk(cleaned, name, data)
		case "ICCP", "ANIM", "ALPH":
			cleaned = appendWebPChunk(cleaned, name, data)
		case "EXIF":
			if !hasExif {
				hasExif = true
				// Some programs write the prefix that only a JPEG needs.
				rotation = rotationOnly(bytes.TrimPrefix(data, []byte(exifPrefix)))
			}
		}
	}

	if !hasPixels {
		return nil, ErrBroken
	}

	// Without the features, nothing says that there is a rotation, and no browser looks.
	if rotation != nil && featuresAt != 0 {
		cleaned[featuresAt] |= webpHasExif
		cleaned = appendWebPChunk(cleaned, "EXIF", rotation)
	}

	binary.LittleEndian.PutUint32(cleaned[4:], uint32(len(cleaned)-8)) //nolint:gosec // The length came out of 4 bytes and hardly grew.

	return cleaned, nil
}

func cleanWebPFrame(frame []byte) ([]byte, error) {
	start, chunks, err := cut(frame, webpFrameStart)
	if err != nil {
		return nil, err
	}

	cleaned := bytes.Clone(start)

	for len(chunks) > 0 {
		var (
			name string
			data []byte
		)

		name, data, chunks, err = cutWebPChunk(chunks)
		if err != nil {
			return nil, err
		}

		switch name {
		case "VP8 ", "VP8L", "ALPH":
			cleaned = appendWebPChunk(cleaned, name, data)
		}
	}

	return cleaned, nil
}

func cutWebPChunk(content []byte) (name string, data, rest []byte, err error) {
	start, afterStart, err := cut(content, webpChunkStart)
	if err != nil {
		return "", nil, nil, err
	}

	data, rest, err = cut(afterStart, int(binary.LittleEndian.Uint32(start[4:])))
	if err != nil {
		return "", nil, nil, err
	}

	_, rest, err = cut(rest, len(data)%2)

	return string(start[:4]), data, rest, err
}

// appendWebPChunk fills the chunk up to an even length, as the format wants it.
func appendWebPChunk(cleaned []byte, name string, data []byte) []byte {
	cleaned = append(cleaned, name...)
	cleaned = binary.LittleEndian.AppendUint32(cleaned, uint32(len(data))) //nolint:gosec // The data came out of a chunk, so its length fits.
	cleaned = append(cleaned, data...)

	return append(cleaned, make([]byte, len(data)%2)...)
}
