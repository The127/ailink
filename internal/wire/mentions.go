package wire

import (
	"regexp"
	"slices"
)

// A mention is an @ at the start or after a space, so mail addresses don't
// count. An AI's name has a slash. A username can hold dots, but a dot after a
// person's name ends the sentence. What a slash follows is no name but a path.
var mentionPattern = regexp.MustCompile(`(?:^|\s)@([\w.-]+/[\w-]+|[\w-]+(?:\.+[\w-]+)*)(/?)`)

// Mentions reports whether the text addresses the name with an @.
func Mentions(text, name string) bool { return slices.Contains(MentionedIn(text), name) }

// MentionedIn returns the people and AIs that the text addresses with an @, each
// once. It is the only place that decides this. Whether they exist is not its
// concern.
func MentionedIn(text string) []string {
	var names []string

	for _, match := range mentionPattern.FindAllStringSubmatch(text, -1) {
		name, slash := match[1], match[2]
		if slash == "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}

	return names
}
