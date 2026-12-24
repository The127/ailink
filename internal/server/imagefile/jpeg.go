package imagefile

import (
	"bytes"
	"encoding/binary"
)

// The second byte of a JPEG marker. The first is always markerStart.
const (
	markerStart = 0xff

	jpegBaselineFrame     = 0xc0
	jpegExtendedFrame     = 0xc1
	jpegProgressiveFrame  = 0xc2
	jpegHuffmanTables     = 0xc4
	jpegFirstRestart      = 0xd0
	jpegLastRestart       = 0xd7
	jpegStartOfImage      = 0xd8
	jpegEndOfImage        = 0xd9
	jpegStartOfScan       = 0xda
	jpegQuantizationTable = 0xdb
	jpegNumberOfLines     = 0xdc
	jpegRestartInterval   = 0xdd
	jpegApp0              = 0xe0
	jpegApp1              = 0xe1
	jpegApp2              = 0xe2
	jpegApp14             = 0xee
	jpegApp15             = 0xef
	jpegComment           = 0xfe
)

const (
	jfifPrefix = "JFIF\x00"
	// A JFIF part is this long before the size of its preview.
	jfifLength = 12

	// An Adobe part says how the colors are stored.
	adobePrefix = "Adobe"
	adobeLength = 12
)

func cleanJPEG(content []byte) ([]byte, error) {
	cleaned := make([]byte, 0, len(content))
	cleaned = append(cleaned, markerStart, jpegStartOfImage)
	rest := content[len(cleaned):]
	hasScan, hasExif := false, false

	for {
		marker, afterMarker, err := nextJPEGMarker(rest)
		if err != nil {
			return nil, err
		}

		if marker == jpegEndOfImage {
			if !hasScan {
				return nil, ErrBroken
			}

			return append(cleaned, markerStart, jpegEndOfImage), nil
		}

		var data []byte

		data, rest, err = cutJPEGSegment(afterMarker)
		if err != nil {
			return nil, err
		}

		switch marker {
		case jpegBaselineFrame, jpegExtendedFrame, jpegProgressiveFrame,
			jpegHuffmanTables, jpegQuantizationTable, jpegRestartInterval, jpegNumberOfLines:
			cleaned = appendJPEGSegment(cleaned, marker, data)
		case jpegStartOfScan:
			hasScan = true

			var pixels []byte

			pixels, rest, err = cut(rest, jpegScanLength(rest))
			if err != nil {
				return nil, err
			}

			cleaned = append(appendJPEGSegment(cleaned, marker, data), pixels...)
		case jpegApp1:
			exif, isExif := bytes.CutPrefix(data, []byte(exifPrefix))
			if !isExif || hasExif {
				continue
			}

			hasExif = true

			if kept := rotationOnly(exif); kept != nil {
				cleaned = appendJPEGSegment(cleaned, marker, append([]byte(exifPrefix), kept...))
			}
		default:
			kept, err := cleanJPEGApplicationData(marker, data)
			if err != nil {
				return nil, err
			}

			if kept != nil {
				cleaned = appendJPEGSegment(cleaned, marker, kept)
			}
		}
	}
}

// cleanJPEGApplicationData returns what stays of a segment that applications
// define, or nil if nothing does.
func cleanJPEGApplicationData(marker byte, data []byte) ([]byte, error) {
	switch {
	case marker == jpegApp0 && bytes.HasPrefix(data, []byte(jfifPrefix)) && len(data) >= jfifLength+2:
		// The two zeros say that the preview has no pixels.
		return append(bytes.Clone(data[:jfifLength]), 0, 0), nil
	case marker == jpegApp2 && bytes.HasPrefix(data, []byte("ICC_PROFILE\x00")):
		return data, nil
	case marker == jpegApp14 && bytes.HasPrefix(data, []byte(adobePrefix)) && len(data) >= adobeLength:
		return data[:adobeLength], nil
	case marker >= jpegApp0 && marker <= jpegApp15, marker == jpegComment:
		return nil, nil
	default:
		return nil, ErrBroken
	}
}

// nextJPEGMarker skips what is no marker, like the decoders of browsers do.
func nextJPEGMarker(content []byte) (marker byte, rest []byte, err error) {
	for index := 1; index < len(content); index++ {
		if content[index-1] == markerStart && content[index] != markerStart && content[index] != 0 {
			return content[index], content[index+1:], nil
		}
	}

	return 0, nil, ErrBroken
}

func cutJPEGSegment(content []byte) (data, rest []byte, err error) {
	length, _, err := cut(content, 2)
	if err != nil {
		return nil, nil, err
	}

	// The length counts itself.
	segment, rest, err := cut(content, int(binary.BigEndian.Uint16(length)))
	if err != nil || len(segment) < len(length) {
		return nil, nil, ErrBroken
	}

	return segment[len(length):], rest, nil
}

func appendJPEGSegment(cleaned []byte, marker byte, data []byte) []byte {
	cleaned = append(cleaned, markerStart, marker)
	cleaned = binary.BigEndian.AppendUint16(cleaned, uint16(len(data)+2)) //nolint:gosec // The data came out of a segment, so its length fits.

	return append(cleaned, data...)
}

// jpegScanLength returns how far the pixels go, or -1 if they never end.
func jpegScanLength(content []byte) int {
	for index := 1; index < len(content); index++ {
		if content[index-1] != markerStart {
			continue
		}

		switch second := content[index]; {
		case second == 0, second == markerStart, second >= jpegFirstRestart && second <= jpegLastRestart:
		default:
			return index - 1
		}
	}

	return -1
}
