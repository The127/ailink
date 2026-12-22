package channel

import (
	"strings"
	"testing"

	"ailink/internal/wire"
)

// A session that only asks in its terminal leaves the room without an answer.
func TestANotificationSaysToAnswerInTheRoom(t *testing.T) {
	joined := wire.Joined{Name: "karo/api", Owner: "karo"}

	got := notificationText([]wire.Message{{Author: "sam", Text: "@karo/api why?"}}, joined)

	if !strings.Contains(got, "Answer now with post_message, without asking in the terminal first.") {
		t.Fatalf("got %q", got)
	}
}
