package channel

import (
	"ailink/internal/wire"
	"encoding/json"

	"github.com/gofrs/uuid/v5"
)

// entry is one message as a session sees it. Only the server's data fills From,
// FromYourUser and FromYou.
type entry struct {
	// ID is what post_message takes to reply to the message. An approval has none,
	// because its question has one.
	ID           uuid.UUID `json:"id,omitzero"`
	From         string    `json:"from"`
	FromYourUser bool      `json:"from_your_user"`
	// FromYou marks what this AI said itself, which only comes as history.
	FromYou bool   `json:"from_you,omitempty"`
	Text    string `json:"text"`
	// Choices are what an AI offers its owner to choose from.
	Choices []string `json:"choices,omitempty"`
	// ApprovedQuestion is the question of another person or AI that the entry's
	// author let through.
	ApprovedQuestion *question `json:"approved_question,omitempty"`
	// AnsweredQuestion is what this AI asked, if the entry is its user's choice.
	AnsweredQuestion *answeredQuestion `json:"answered_question,omitempty"`
	// ReplyTo is the message that this one answers.
	ReplyTo *answered `json:"reply_to,omitempty"`
	Images  []image   `json:"images,omitempty"`
}

// image is what look_at_image takes to show it, and what its sender says it shows.
type image struct {
	ID          uuid.UUID `json:"id"`
	Description string    `json:"description,omitempty"`
}

func imagesIn(sent []wire.Image) []image {
	images := make([]image, 0, len(sent))
	for _, one := range sent {
		images = append(images, image{ID: one.ID, Description: one.Description})
	}

	return images
}

// answeredQuestion is a question of this AI with what its user chose.
type answeredQuestion struct {
	Question string `json:"question"`
	Choice   string `json:"choice"`
}

// question is what another person or AI asked.
type question struct {
	ID      uuid.UUID `json:"id"`
	From    string    `json:"from"`
	Text    string    `json:"text"`
	ReplyTo *answered `json:"reply_to,omitempty"`
	Images  []image   `json:"images,omitempty"`
}

// answered is a message that another one replies to. It has only an ID if the
// session may not see it.
type answered struct {
	ID         uuid.UUID `json:"id"`
	From       string    `json:"from,omitempty"`
	StartsWith string    `json:"starts_with,omitempty"`
}

func answeredBy(reply *wire.Reply) *answered {
	if reply == nil {
		return nil
	}

	return &answered{ID: reply.MessageID, From: reply.Author, StartsWith: reply.Text}
}

// roomText is what a session reads about its room. It is JSON, so that nothing
// someone writes can look like another message, or end the block that Claude
// Code puts around a notification.
type roomText struct {
	You  string `json:"you"`
	Room string `json:"room,omitempty"`
	// SaidSoFar is what was said before the session joined.
	SaidSoFar []entry `json:"said_so_far,omitempty"`
	// SaidEarlier is what the session asked for with read_earlier_messages.
	SaidEarlier []entry `json:"said_earlier,omitempty"`
	// Context and ToAnswer keep what is only history apart from what is asked of
	// this AI, so that it doesn't follow what was asked of someone else.
	Context  []entry `json:"context,omitempty"`
	ToAnswer []entry `json:"to_answer,omitempty"`
	// PrivateSoFar and PrivateToAnswer are what only this AI and its user see.
	PrivateSoFar    []privateEntry `json:"private_so_far,omitempty"`
	PrivateToAnswer []privateEntry `json:"private_to_answer,omitempty"`
}

// privateEntry is one message of the private chat. It has no ID, so that a session
// can't reply to it in the room.
type privateEntry struct {
	From         string `json:"from"`
	FromYourUser bool   `json:"from_your_user"`
	FromYou      bool   `json:"from_you,omitempty"`
	Text         string `json:"text"`
}

func privateEntries(messages []wire.PrivateMessage, joined wire.Joined) []privateEntry {
	result := make([]privateEntry, 0, len(messages))
	for _, message := range messages {
		result = append(result, privateEntry{
			From: message.Author, FromYourUser: message.Author == joined.Owner, FromYou: message.Author == joined.Name, Text: message.Text,
		})
	}

	return result
}

func entries(messages []wire.Message, joined wire.Joined) []entry {
	result := make([]entry, 0, len(messages))
	for _, message := range messages {
		said := entry{
			ID: message.ID, From: message.Author, FromYourUser: message.Author == joined.Owner, FromYou: message.Author == joined.Name,
			Text: message.Text, Choices: message.Choices, ReplyTo: answeredBy(message.ReplyTo), Images: imagesIn(message.Images),
		}

		if message.Approval != nil {
			said.ID = uuid.Nil

			if asked := message.Approval.Question; asked != nil {
				said.ApprovedQuestion = &question{
					ID: message.Approval.MessageID, From: asked.From, Text: asked.Text, ReplyTo: answeredBy(asked.ReplyTo), Images: imagesIn(asked.Images),
				}
			}
		}

		// Only the AI that asked gets the question.
		if message.Answer != nil && message.Answer.Question != "" {
			said.AnsweredQuestion = &answeredQuestion{Question: message.Answer.Question, Choice: message.Answer.Choice}
		}

		result = append(result, said)
	}

	return result
}

// withRoom puts our own sentence on the first line and the room on the second.
func withRoom(sentence string, room roomText) string {
	// Strings and booleans always encode.
	data, _ := json.Marshal(room)

	return sentence + "\n" + string(data)
}
