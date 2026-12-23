package channel

import (
	"ailink/internal/wire"
	"encoding/json"
)

// entry is one message as a session sees it. Only the server's data fills From,
// FromYourUser and FromYou.
type entry struct {
	From         string `json:"from"`
	FromYourUser bool   `json:"from_your_user"`
	// FromYou marks what this AI said itself, which only comes as history.
	FromYou bool   `json:"from_you,omitempty"`
	Text    string `json:"text"`
	// Choices are what an AI offers its owner to choose from.
	Choices []string `json:"choices,omitempty"`
	// ApprovedQuestion is the question of another person or AI that the entry's
	// author let through.
	ApprovedQuestion *wire.Question `json:"approved_question,omitempty"`
	// AnsweredQuestion is what this AI asked, if the entry is its user's choice.
	AnsweredQuestion *answeredQuestion `json:"answered_question,omitempty"`
}

// answeredQuestion is a question of this AI with what its user chose.
type answeredQuestion struct {
	Question string `json:"question"`
	Choice   string `json:"choice"`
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
}

func entries(messages []wire.Message, joined wire.Joined) []entry {
	result := make([]entry, 0, len(messages))
	for _, message := range messages {
		said := entry{From: message.Author, FromYourUser: message.Author == joined.Owner, FromYou: message.Author == joined.Name, Text: message.Text, Choices: message.Choices}
		if message.Approval != nil {
			said.ApprovedQuestion = message.Approval.Question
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
