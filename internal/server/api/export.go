package api

import (
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"iter"
	"strings"

	"github.com/The127/mediatr"
	"github.com/gofrs/uuid/v5"
)

// exportRoom returns the parts of a Markdown file with the whole room. Each part is
// read only when the one before it was sent, and nothing holds the database in between.
func (apiServer server) exportRoom(ctx context.Context, input *inRoomInput) iter.Seq2[string, error] {
	return func(send func(part string, err error) bool) {
		query := queries.ReadExportPart{RoomID: input.RoomID, Person: input.Username}

		for hasMore := true; hasMore; {
			read, err := mediatr.Send[queries.ReadExportPartResult](ctx, apiServer.config.Mediator, query)
			if err != nil {
				send("", err)
				return
			}

			if !send(exportedPart(read, query.After.IsNil()), nil) {
				return
			}

			if hasMore = read.HasMore; hasMore {
				query.After = read.Messages[len(read.Messages)-1].ID
			}
		}
	}
}

func exportedPart(read queries.ReadExportPartResult, isFirst bool) string {
	var part strings.Builder

	if isFirst {
		part.WriteString("# " + asPlainMarkdown(read.RoomName) + "\n")
	}

	for _, message := range read.Messages {
		part.WriteString("\n" + exportedMessage(message, read.Answered, read.Images[message.ID]))
	}

	return part.String()
}

// exportedMessage is who wrote the message and when, and then its text as a quote.
// Only ailink writes outside of the quotes, and what others chose there, like a
// description, is escaped. So nobody can write something that looks like the
// message of someone else.
func exportedMessage(message models.Message, answered map[uuid.UUID]models.Message, images []models.ImageInfo) string {
	var exported strings.Builder

	exported.WriteString(authorAndTime(message))

	if message.RepliesTo != nil {
		if answeredMessage, found := answered[*message.RepliesTo]; found {
			exported.WriteString(", in reply to " + nameOf(answeredMessage))
		}
	}

	if message.Answers != nil {
		exported.WriteString(", chose this answer")
	}

	exported.WriteString("\n\n" + asQuote(message.Text) + "\n")

	for index, image := range images {
		if index == 0 {
			exported.WriteString("\n")
		}

		if image.Description == "" {
			exported.WriteString("- Image without a description\n")
		} else {
			exported.WriteString("- Image: " + asPlainMarkdown(image.Description) + "\n")
		}
	}

	return exported.String()
}

func authorAndTime(message models.Message) string {
	return "**" + asPlainMarkdown(message.Author) + "**, " + exportedTime(message)
}

// nameOf tells which message is meant, without its text.
func nameOf(message models.Message) string {
	kind := "the message"
	if message.Deleted {
		kind = "a deleted message"
	}

	return kind + " by " + asPlainMarkdown(message.Author) + " from " + exportedTime(message)
}

func exportedTime(message models.Message) string {
	return message.SentAt.UTC().Format("2006-01-02 15:04:05") + " UTC"
}
