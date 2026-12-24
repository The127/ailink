package imagefile

import (
	"bytes"
	"encoding/binary"
)

const (
	exifPrefix = "Exif\x00\x00"

	tiffHeaderLength = 8
	tiffEntryLength  = 12
	orientationTag   = 0x0112
	shortType        = 3

	// upright is the rotation of an image that is shown as it is stored.
	upright = 1
	// lastOrientation is the highest value that the standard has.
	lastOrientation = 8
)

// rotationOnly returns Exif data that holds only the rotation of the given one, or
// nil if there is none. Browsers ignore broken Exif data, and so does this.
func rotationOnly(exif []byte) []byte {
	orientation := orientationOf(exif)
	if orientation <= upright || orientation > lastOrientation {
		return nil
	}

	return []byte{
		'M', 'M', 0, 42, 0, 0, 0, tiffHeaderLength,
		0, 1, // The number of entries.
		orientationTag >> 8, orientationTag & 0xff, 0, shortType, 0, 0, 0, 1, 0, byte(orientation), 0, 0,
		0, 0, 0, 0, // There is no other directory, which would be the preview.
	}
}

// orientationOf returns 0 if the Exif data doesn't say it.
func orientationOf(exif []byte) uint16 {
	if len(exif) < tiffHeaderLength {
		return 0
	}

	var order binary.ByteOrder

	switch {
	case bytes.HasPrefix(exif, []byte("II*\x00")):
		order = binary.LittleEndian
	case bytes.HasPrefix(exif, []byte("MM\x00*")):
		order = binary.BigEndian
	default:
		return 0
	}

	_, directory, err := cut(exif, int(order.Uint32(exif[4:])))
	if err != nil || len(directory) < 2 {
		return 0
	}

	entries := directory[2:]

	for range order.Uint16(directory) {
		if len(entries) < tiffEntryLength {
			return 0
		}

		if order.Uint16(entries) == orientationTag && order.Uint16(entries[2:]) == shortType && order.Uint32(entries[4:]) == 1 {
			return order.Uint16(entries[8:])
		}

		entries = entries[tiffEntryLength:]
	}

	return 0
}
