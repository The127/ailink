package channel

import (
	"ailink/internal/models"
	"ailink/internal/wire"
	"encoding/json"
	"fmt"
)

// entry is one message as a session sees it. Only the server's data fills From
// and FromYourUser.
type entry struct {
	From         string `json:"from"`
	FromYourUser bool   `json:"from_your_user"`
	Text         string `json:"text"`
	// ApprovedQuestion is another AI's question that the entry's author let through.
	ApprovedQuestion *wire.Question `json:"approved_question,omitempty"`
}

// roomText is what a session reads about its room. It is JSON, so that nothing
// someone writes can look like another message, or end the block that Claude
// Code puts around a notification.
type roomText struct {
	You  string `json:"you"`
	Room string `json:"room,omitempty"`
	// SaidSoFar is what was said before the session joined.
	SaidSoFar []entry `json:"said_so_far,omitempty"`
	// Context and ToAnswer keep what is only history apart from what is asked of
	// this AI, so that it doesn't follow what was asked of someone else.
	Context  []entry `json:"context,omitempty"`
	ToAnswer []entry `json:"to_answer,omitempty"`
}

func welcome(joined wire.Joined) string {
	sentence := fmt.Sprintf("You are %s and joined the room. Your user is %s.", joined.Name, joined.Owner)

	return withRoom(sentence, roomText{You: joined.Name, Room: joined.Room.Name, SaidSoFar: entries(joined.Recent, joined.Owner)})
}

// notificationText repeats the name every time, because a session can see its
// first notification before it has read anything else.
func notificationText(messages []wire.Message, joined wire.Joined) string {
	var history, mentions []wire.Message

	for _, message := range messages {
		if models.Mentions(message.Text, joined.Name) {
			mentions = append(mentions, message)
		} else {
			history = append(history, message)
		}
	}

	sentence := fmt.Sprintf("You are %s in the room. Answer the messages in to_answer now with post_message, "+
		"without asking in the terminal first.", joined.Name)

	return withRoom(sentence, roomText{
		You: joined.Name, Context: entries(history, joined.Owner), ToAnswer: entries(mentions, joined.Owner),
	})
}

func entries(messages []wire.Message, owner string) []entry {
	result := make([]entry, 0, len(messages))
	for _, message := range messages {
		said := entry{From: message.Author, FromYourUser: message.Author == owner, Text: message.Text}
		if message.Approval != nil {
			said.ApprovedQuestion = message.Approval.Question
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
