package channel

import (
	"ailink/internal/models"
	"ailink/internal/wire"
	"fmt"
	"strings"
)

func welcome(joined wire.Joined) string {
	text := fmt.Sprintf("You are %s in the room %q. Your user is %s.", joined.Name, joined.Room.Name, joined.Owner)
	if len(joined.Recent) == 0 {
		return text + " Nothing has been said yet."
	}

	return text + " Said so far:\n" + strings.Join(lines(joined.Recent, joined.Owner), "\n")
}

// notificationText keeps the history apart, so that an AI doesn't follow what
// was asked of someone else. The name is repeated every time, because a session
// can see its first notification before it has read anything else.
func notificationText(messages []wire.Message, joined wire.Joined) string {
	var history, mentions []wire.Message

	for _, message := range messages {
		if models.Mentions(message.Text, joined.Name) {
			mentions = append(mentions, message)
		} else {
			history = append(history, message)
		}
	}

	text := "You are " + joined.Name + " in the room.\n\n"
	if len(history) > 0 {
		text += "Earlier in the room, for context only:\n" + strings.Join(lines(history, joined.Owner), "\n") + "\n\n"
	}

	return text + "For you to answer:\n" + strings.Join(lines(mentions, joined.Owner), "\n") +
		"\n\nAnswer now with post_message, without asking in the terminal first."
}

// lines marks what your own user wrote. A line break in a message is indented,
// so that nobody can fake a line by someone else.
func lines(messages []wire.Message, owner string) []string {
	result := make([]string, 0, len(messages))
	for _, message := range messages {
		author := message.Author
		if author == owner {
			author += " (your user)"
		}

		result = append(result, author+": "+strings.ReplaceAll(message.Text, "\n", "\n    "))
	}

	return result
}
