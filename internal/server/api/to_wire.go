package api

import (
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"ailink/internal/wire"
	"time"

	"github.com/gofrs/uuid/v5"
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
	result.Unread, result.HasPrivateNews, result.InvitedBy = room.Unread, room.HasPrivateNews, room.InvitedBy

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
// which of their AIs got a message of another one without an approval, and which
// didn't because of the owner's limit. Nobody else is told, because it shows what the
// AIs' owners chose.
func toWireMessageFor(reader string) func(models.Message) wire.Message {
	return func(message models.Message) wire.Message {
		result := toWireMessage(message)
		if message.Author == reader {
			result.WaitsFor = message.WaitsForNames()
		}

		if message.AuthorsOwner() == reader {
			result.LetThroughTo, result.OverLimitFor = message.LetThroughToNames(), message.OverLimitForNames()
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

// toWireImages returns nil for no images, because most messages have none and the
// field is left out then.
func toWireImages(images []models.ImageInfo) []wire.Image {
	if len(images) == 0 {
		return nil
	}

	return toWireList(images, func(image models.ImageInfo) wire.Image {
		return wire.Image{ID: image.ID, Description: image.Description}
	})
}

func toWireOwnImage(image queries.OwnImage) wire.OwnImage {
	return wire.OwnImage{ID: image.ID, Description: image.Description, Bytes: image.Size, SentAt: image.SentAt, RoomName: image.RoomName}
}

// withImages puts the images on their messages, and on the approved questions
// that come with an approval.
func withImages(messages []wire.Message, images map[uuid.UUID][]models.ImageInfo) []wire.Message {
	for index, message := range messages {
		messages[index].Images = toWireImages(images[message.ID])

		if message.Approval != nil && message.Approval.Question != nil {
			message.Approval.Question.Images = toWireImages(images[message.Approval.MessageID])
		}
	}

	return messages
}

func toWirePermissionRequest(owned models.OwnedPermissionRequest) wire.PermissionRequest {
	return wire.PermissionRequest{
		ID: owned.Request.ID, RoomID: owned.RoomID, Agent: owned.AgentName, Tool: owned.Request.Tool, Description: owned.Request.Description,
		Arguments: owned.Request.Arguments, ArgumentsComplete: owned.Request.ArgumentsComplete, AskedAt: time.Unix(owned.Request.AskedAt, 0).UTC(),
	}
}

func toWireMention(mention models.Mention) wire.Mention {
	return wire.Mention{RoomID: mention.RoomID, RoomName: mention.RoomName, MessageID: mention.MessageID, Author: mention.Author}
}

func toWirePrivateNews(news models.PrivateNews) wire.PrivateNews {
	return wire.PrivateNews{RoomID: news.RoomID, RoomName: news.RoomName, Agent: news.AgentName, MessageID: news.NewestMessageID}
}

func toWireMember(member models.RoomMember) wire.Member {
	return wire.Member{ID: member.ID, Username: member.Person, Manages: member.Manages}
}

func toWirePrivateMessage(agent models.Agent) func(models.PrivateMessage) wire.PrivateMessage {
	return func(message models.PrivateMessage) wire.PrivateMessage {
		author := agent.Owner
		if message.FromAgent {
			author = agent.FullName()
		}

		return wire.PrivateMessage{ID: message.ID, Author: author, Text: message.Text, SentAt: message.SentAt, Deleted: message.Deleted, Deletes: message.Deletes}
	}
}

func toWireAgent(presence queries.Presence) wire.Agent {
	return wire.Agent{
		ID: presence.Agent.ID, Owner: presence.Agent.Owner, Name: presence.Agent.Name,
		Connected: presence.Connected, GotMessageIDs: presence.GotMessageIDs, PrivateNews: presence.UnreadPrivateCount,
	}
}
