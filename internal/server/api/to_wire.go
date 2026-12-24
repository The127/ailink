package api

import (
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
)

// toWireList converts each item. An empty list is not nil, because nil would
// encode as null and a client expects [].
func toWireList[Item, WireItem any](items []Item, toWireItem func(Item) WireItem) []WireItem {
	wireItems := make([]WireItem, 0, len(items))
	for _, item := range items {
		wireItems = append(wireItems, toWireItem(item))
	}

	return wireItems
}

func toWireRoom(room models.Room) wire.Room {
	return wire.Room{
		ID: room.ID, Name: room.Name, OpenedBy: room.OpenedBy, OpenedAt: room.OpenedAt,
		ClosedBy: room.ClosedBy, ClosedAt: room.ClosedAt,
	}
}

func toWireRoomForPerson(room models.RoomForPerson) wire.Room {
	result := toWireRoom(room.Room)
	result.Unread = room.Unread

	return result
}

func toWireMessage(message models.Message) wire.Message {
	result := wire.Message{
		ID: message.ID, Author: message.Author, Text: message.Text, SentAt: message.SentAt, Mentions: wire.MentionedIn(message.Text),
		Deleted: message.Deleted, Deletes: message.Deletes, Choices: message.OfferedChoices(), ReplyTo: toWireReply(message),
	}
	if message.Answers != nil && !message.Deleted {
		result.Answer = &wire.Answer{MessageID: *message.Answers, Choice: message.Choice}
	}

	if message.Approves != nil && message.ApprovesFor != nil {
		result.Approval = &wire.Approval{MessageID: *message.Approves, Agent: *message.ApprovesFor}
	}

	if message.Event != nil {
		result.Event = *message.Event
	}

	return result
}

// toWireMessageFor also tells the reader which AIs their own messages wait for,
// and which of their AIs got a message of another one without an approval. Nobody
// else is told, because it shows what the AIs' owners chose.
func toWireMessageFor(reader string) func(models.Message) wire.Message {
	return func(message models.Message) wire.Message {
		result := toWireMessage(message)
		if message.Author == reader {
			result.WaitsFor = message.WaitsForNames()
		}

		if message.AuthorsOwner() == reader {
			result.LetThroughTo = message.LetThroughToNames()
		}

		return result
	}
}

func toWireOtherPeople(answersEveryone bool) string {
	if answersEveryone {
		return wire.AnswerEveryone
	}

	return wire.AskFirst
}

func toWireOpenQuestion(question models.OpenQuestion) wire.OpenQuestion {
	return wire.OpenQuestion{
		RoomID: question.RoomID, MessageID: question.MessageID, Agent: question.AgentName,
		From: question.Author, Text: question.Text, AskedAt: question.AskedAt,
	}
}

func toWireMention(mention models.Mention) wire.Mention {
	return wire.Mention{RoomID: mention.RoomID, RoomName: mention.RoomName, MessageID: mention.MessageID, Author: mention.Author}
}

func toWireMember(member models.RoomMember) wire.Member {
	return wire.Member{ID: member.ID, Username: member.Person}
}

func toWireAgent(presence queries.Presence) wire.Agent {
	return wire.Agent{
		ID: presence.Agent.ID, Owner: presence.Agent.Owner, Name: presence.Agent.Name,
		Connected: presence.Connected, GotMessageIDs: presence.GotMessageIDs,
	}
}
