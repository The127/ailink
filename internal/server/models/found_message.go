package models

import (
	"time"
	"unicode/utf8"

	"github.com/gofrs/uuid/v5"
)

// FoundMessage is a message that a search found, in any room.
type FoundMessage struct {
	RoomID    uuid.UUID
	RoomName  string
	MessageID uuid.UUID
	Author    string
	SentAt    time.Time
	Text      string
}

// These are how many characters an excerpt shows before and after the match.
const (
	excerptBefore = 60
	excerptAfter  = 120
)

// Excerpt is the part of the text around the first place where it holds searched.
// Dots stand for what is left out. Without the text it is the start.
func (found FoundMessage) Excerpt(searched string) string {
	start, end := 0, 0
	if index := indexIgnoringCase(found.Text, searched); index >= 0 {
		start, end = index, index+len(searched)
	}

	for range excerptBefore {
		_, size := utf8.DecodeLastRuneInString(found.Text[:start])
		start -= size
	}

	for range excerptAfter {
		_, size := utf8.DecodeRuneInString(found.Text[end:])
		end += size
	}

	excerpt := found.Text[start:end]
	if start > 0 {
		excerpt = "…" + excerpt
	}

	if end < len(found.Text) {
		excerpt += "…"
	}

	return excerpt
}

// indexIgnoringCase finds searched like the database does, for which only the
// letters A to Z have no case. It returns -1 if the text doesn't hold it.
func indexIgnoringCase(text, searched string) int {
	for start := range len(text) - len(searched) + 1 {
		if equalIgnoringCase(text[start:start+len(searched)], searched) {
			return start
		}
	}

	return -1
}

func equalIgnoringCase(first, second string) bool {
	for index := range len(first) {
		if lowerLetter(first[index]) != lowerLetter(second[index]) {
			return false
		}
	}

	return true
}

func lowerLetter(letter byte) byte {
	if 'A' <= letter && letter <= 'Z' {
		return letter + 'a' - 'A'
	}

	return letter
}
