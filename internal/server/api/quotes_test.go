package api

import (
	"ailink/internal/server/models"
	"ailink/internal/wire"
	"strings"
	"testing"

	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
)

func TestAQuoteIsTheStartOfTheMessageInOneLine(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]string{
		"why?":                           "why?",
		"  one\n\n\ttwo  ":               "one two",
		strings.Repeat("ü", 140):         strings.Repeat("ü", 140),
		strings.Repeat("ü", 141):         strings.Repeat("ü", 140) + "…",
		strings.Repeat("x", 139) + " yz": strings.Repeat("x", 139) + "…",
	} {
		// act
		start := startOf(text)

		// assert
		assert.Equal(t, want, start)
	}
}

func TestAReplyOnlyNamesAMessageThatItsReaderMayNotSee(t *testing.T) {
	t.Parallel()

	// arrange
	hiddenID, deletedID := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	reply := wire.Message{ReplyTo: &wire.Reply{MessageID: hiddenID}}
	replyToDeleted := wire.Message{ReplyTo: &wire.Reply{MessageID: deletedID}}
	answered := map[uuid.UUID]models.Message{deletedID: {ID: deletedID, Author: "sam", Deleted: true}}

	// act
	messages := withQuotes([]wire.Message{reply, replyToDeleted, {Text: "no reply"}}, answered)

	// assert
	assert.Equal(t, []wire.Message{
		{ReplyTo: &wire.Reply{MessageID: hiddenID}},
		{ReplyTo: &wire.Reply{MessageID: deletedID, Author: "sam", Deleted: true}},
		{Text: "no reply"},
	}, messages)
}
