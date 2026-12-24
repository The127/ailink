package imagefile

import "slices"

const (
	gifHeaderLength = 13

	gifExtension = 0x21
	gifFrame     = 0x2c
	gifEnd       = 0x3b

	// The second byte of an extension.
	gifFrameControl = 0xf9
	gifApplication  = 0xff

	gifFrameLength = 9
)

func cleanGIF(content []byte) ([]byte, error) {
	header, _, err := cut(content, gifHeaderLength)
	if err != nil {
		return nil, err
	}

	start, rest, err := cut(content, gifHeaderLength+gifColorTableLength(header[10]))
	if err != nil {
		return nil, err
	}

	cleaned := append(make([]byte, 0, len(content)), start...)
	hasFrame := false

	for {
		var kind, block []byte

		kind, _, err = cut(rest, 1)
		if err != nil {
			return nil, err
		}

		switch kind[0] {
		case gifEnd:
			if !hasFrame {
				return nil, ErrBroken
			}

			return append(cleaned, gifEnd), nil
		case gifFrame:
			hasFrame = true
			block, rest, err = cutGIFFrame(rest)
		case gifExtension:
			block, rest, err = cutGIFExtension(rest)
		default:
			return nil, ErrBroken
		}

		if err != nil {
			return nil, err
		}

		cleaned = append(cleaned, block...)
	}
}

// gifColorTableLength reads it from the flags of the file or of a frame.
func gifColorTableLength(flags byte) int {
	if flags&0x80 == 0 {
		return 0
	}

	return 3 << (flags&7 + 1)
}

func cutGIFFrame(content []byte) (frame, rest []byte, err error) {
	descriptor, _, err := cut(content, 1+gifFrameLength)
	if err != nil {
		return nil, nil, err
	}

	// One more byte says how the pixels are compressed.
	start, pixels, err := cut(content, len(descriptor)+gifColorTableLength(descriptor[gifFrameLength])+1)
	if err != nil {
		return nil, nil, err
	}

	length, err := gifBlocksLength(pixels)
	if err != nil {
		return nil, nil, err
	}

	return cut(content, len(start)+length)
}

// cutGIFExtension returns what stays of the extension, which can be nothing.
func cutGIFExtension(content []byte) (kept, rest []byte, err error) {
	start, blocks, err := cut(content, 2)
	if err != nil {
		return nil, nil, err
	}

	length, err := gifBlocksLength(blocks)
	if err != nil {
		return nil, nil, err
	}

	extension, rest, err := cut(content, len(start)+length)
	if err != nil {
		return nil, nil, err
	}

	switch start[1] {
	case gifFrameControl:
		// It has one block of 4 bytes.
		if len(extension) != 8 || blocks[0] != 4 {
			return nil, nil, ErrBroken
		}

		return extension, rest, nil
	case gifApplication:
		return cleanGIFApplication(extension), rest, nil
	default:
		return nil, rest, nil
	}
}

// cleanGIFApplication keeps how often an animation repeats, and the color profile.
func cleanGIFApplication(extension []byte) []byte {
	const (
		// The start of the extension, the length of the name and the name.
		nameEnd = 14
		// After the name comes a block of 3 bytes: a 1 and how often it repeats.
		repeatsEnd = nameEnd + 4
	)

	if len(extension) < nameEnd || extension[2] != nameEnd-3 {
		return nil
	}

	switch string(extension[3:nameEnd]) {
	case "NETSCAPE2.0", "ANIMEXTS1.0":
		if len(extension) <= repeatsEnd || extension[nameEnd] != 3 || extension[nameEnd+1] != 1 {
			return nil
		}

		return append(slices.Clone(extension[:repeatsEnd]), 0)
	case "ICCRGBG1012":
		return extension
	default:
		return nil
	}
}

// gifBlocksLength returns how long a list of blocks is. Each block starts with
// its length, and an empty one ends the list.
func gifBlocksLength(content []byte) (int, error) {
	for index := 0; index < len(content); index += 1 + int(content[index]) {
		if content[index] == 0 {
			return index + 1, nil
		}
	}

	return 0, ErrBroken
}
