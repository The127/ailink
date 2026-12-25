// Package wire is what goes over HTTP between the server and its clients.
package wire

import (
	"time"

	"github.com/gofrs/uuid/v5"
)

// Room is one thread about one problem.
type Room struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	OpenedBy string    `json:"openedBy"`
	OpenedAt time.Time `json:"openedAt"`
	// ClosedBy and ClosedAt are only set while the room is closed.
	ClosedBy *string    `json:"closedBy,omitempty"`
	ClosedAt *time.Time `json:"closedAt,omitempty"`
	// Unread says that others wrote something that the caller hasn't read. Only
	// the list of rooms says it.
	Unread bool `json:"unread,omitempty"`
	// HasPrivateNews says that one of the caller's own AIs in the room wrote to them in
	// private and they haven't read it. Only the list of rooms says it.
	HasPrivateNews bool `json:"hasPrivateNews,omitempty"`
	// InvitedBy is who invited the caller. It is left out once the caller has read the
	// room, and only the list of rooms says it.
	InvitedBy *string `json:"invitedBy,omitempty"`
}

// Message is one entry in a room's thread.
type Message struct {
	ID     uuid.UUID `json:"id"`
	Author string    `json:"author"`
	Text   string    `json:"text"`
	SentAt time.Time `json:"sentAt"`
	// Mentions names the people and AIs that Text addresses, like "sam" or "karo/api".
	Mentions []string `json:"mentions,omitempty"`
	// Event is set on what the server writes when something happens to Author. They
	// joined or left the room, manage it from now on because it was handed to them,
	// took it over from someone who stayed away, or renamed it. Such an entry has no
	// Text.
	Event string `json:"event,omitempty" enum:"joined,left,manages,took-over,renamed"`
	// WaitsFor names the AIs whose owners had to be asked when the message was
	// posted. It stays when they approve it. Only the message's author is told.
	WaitsFor []string `json:"waitsFor,omitempty"`
	// LetThroughTo names the other AIs that got this message of an AI without an
	// approval, because their owner lets their own AIs talk to each other. Only that
	// owner is told.
	LetThroughTo []string `json:"letThroughTo,omitempty"`
	// Approval is set on the message by which an owner approves a question.
	Approval *Approval `json:"approval,omitempty"`
	// Deleted says that someone deleted what was written here, so Text is empty.
	Deleted bool `json:"deleted,omitempty"`
	// Deletes is only set on the entry that says that a message was deleted. It
	// names that message, and has no Text.
	Deletes *uuid.UUID `json:"deletes,omitempty"`
	// Choices are what the AI that wrote the message offers its owner to choose from.
	Choices []string `json:"choices,omitempty"`
	// Answer is set on the message by which an owner picks one of the choices.
	Answer *Answer `json:"answer,omitempty"`
	// ReplyTo is set on a message that answers another one.
	ReplyTo *Reply `json:"replyTo,omitempty"`
	// Images are what the author added to the message, in their order.
	Images []Image `json:"images,omitempty"`
}

// Image is a picture in a message. It has a request of its own for its content.
type Image struct {
	ID uuid.UUID `json:"id"`
	// Description says what the image shows. Its sender may have left it out.
	Description string `json:"description,omitempty"`
}

// OwnImages are the largest images that the caller and their AIs added to messages, in
// every room, and how much space all of them take.
type OwnImages struct {
	// UsedBytes also counts the images that aren't in the list.
	UsedBytes int `json:"usedBytes"`
	// SpaceBytes is how much all images of the caller and their AIs can take.
	SpaceBytes int `json:"spaceBytes"`
	// Images holds up to 100 of them, the largest first.
	Images []OwnImage `json:"images"`
	// HasMore says that the caller has smaller ones too.
	HasMore bool `json:"hasMore"`
}

// OwnImage is an image that the caller or one of their AIs added to a message.
type OwnImage struct {
	ID          uuid.UUID `json:"id"`
	Description string    `json:"description,omitempty"`
	Bytes       int       `json:"bytes"`
	SentAt      time.Time `json:"sentAt"`
	// RoomName is missing if the caller left the room.
	RoomName *string `json:"roomName,omitempty"`
}

// Reply is the message that another one answers.
type Reply struct {
	MessageID uuid.UUID `json:"messageId"`
	// Author and Text are missing if the reader is an AI that may not see the
	// message, like one that waits for its owner. An AI isn't told about a
	// deletion either.
	Author string `json:"author,omitempty"`
	// Text is the start of what was written, in one line.
	Text string `json:"text,omitempty"`
	// Deleted says that someone deleted the message, so Text is empty.
	Deleted bool `json:"deleted,omitempty"`
}

// History is a part of a room's thread.
type History struct {
	// Messages are in order, the oldest first.
	Messages []Message `json:"messages"`
	// HasOlder says whether the room has messages before these.
	HasOlder bool `json:"hasOlder"`
	// FirstUnreadID is the oldest message of others that the caller hasn't read. It
	// can be older than these messages. Only the newest part of the thread has it.
	FirstUnreadID *uuid.UUID `json:"firstUnreadId,omitempty"`
}

// EarlierMessages is a part of a room's thread, as far as an AI may see it.
type EarlierMessages struct {
	// Messages are in order, the oldest first. The list can be empty although
	// there are older ones, when the AI may see nothing in this part.
	Messages []Message `json:"messages"`
	// HasOlder says whether something was said before this part.
	HasOlder bool `json:"hasOlder"`
	// FirstMessageID is where this part starts, to ask for what came before it. The
	// AI may not see that message. It is all zeros when the part is empty.
	FirstMessageID uuid.UUID `json:"firstMessageId"`
}

// Approval lets the question of a person or an AI through to an AI.
type Approval struct {
	MessageID uuid.UUID `json:"messageId"`
	Agent     string    `json:"agent"`
	// Question is only filled for the AI that may now answer it.
	Question *Question `json:"question,omitempty"`
}

// Answer is the choice of an AI's owner.
type Answer struct {
	MessageID uuid.UUID `json:"messageId"`
	Choice    string    `json:"choice"`
	// Question is what the AI asked. Only that AI gets it here, because a new
	// session of it may not know the question.
	Question string `json:"question,omitempty"`
}

// Question is what another person or AI asked.
type Question struct {
	From string `json:"from"`
	Text string `json:"text"`
	// ReplyTo is set if the question answers another message.
	ReplyTo *Reply  `json:"replyTo,omitempty"`
	Images  []Image `json:"images,omitempty"`
}

// OpenQuestion is what another person or AI asked one of the caller's AIs, which
// doesn't get it before the caller approves it.
type OpenQuestion struct {
	RoomID    uuid.UUID `json:"roomId"`
	MessageID uuid.UUID `json:"messageId"`
	// Agent is the name of the AI that was asked, without its owner.
	Agent   string    `json:"agent"`
	From    string    `json:"from"`
	Text    string    `json:"text"`
	AskedAt time.Time `json:"askedAt"`
	// Images are here because the AI gets them too once the caller approves the question.
	Images []Image `json:"images,omitempty"`
}

// Changes says which lists the caller has to load again. It holds nothing of what is in them.
type Changes struct {
	// Mark is what to send with the next request, so that no change is missed in between.
	Mark  string   `json:"mark"`
	Lists []string `json:"lists" enum:"rooms,members,agents,questions,permission-requests,mentions,private-news"`
}

// RecentMentions is what others said to the caller since an earlier message.
type RecentMentions struct {
	// LastMessageID is the newest message of the caller's rooms, to ask again after it. It
	// is all zeros while there are no messages.
	LastMessageID uuid.UUID `json:"lastMessageId"`
	Mentions      []Mention `json:"mentions"`
}

// Mention is a message that addresses the caller. It has no text, because it is
// for notifications, which also show on a locked screen.
type Mention struct {
	RoomID    uuid.UUID `json:"roomId"`
	RoomName  string    `json:"roomName"`
	MessageID uuid.UUID `json:"messageId"`
	Author    string    `json:"author"`
}

// FoundMessages is what a search found in the caller's rooms, the newest first.
type FoundMessages struct {
	Messages []FoundMessage `json:"messages"`
	// HasMore says that older messages hold the text too. A search returns up to 50.
	HasMore bool `json:"hasMore"`
}

// FoundMessage is a message that holds the text of a search.
type FoundMessage struct {
	RoomID    uuid.UUID `json:"roomId"`
	RoomName  string    `json:"roomName"`
	MessageID uuid.UUID `json:"messageId"`
	Author    string    `json:"author"`
	SentAt    time.Time `json:"sentAt"`
	// Excerpt is the part of the message around the first match.
	Excerpt string `json:"excerpt"`
}

// Member is a person in a room. For everyone else the room doesn't exist.
type Member struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	// Manages says that the person can remove others from the room and hand it over.
	// Exactly one member does.
	Manages bool `json:"manages,omitempty"`
	// Away is only ever set for the member who manages the room. It says that they
	// haven't used ailink for so long that every other member can take the room over.
	// Only the list of members says it.
	Away bool `json:"away,omitempty"`
}

// UsernameCheck says whether an invite would reach someone.
type UsernameCheck struct {
	// HasUsedAilink says that someone with that name has logged in at some time.
	HasUsedAilink bool `json:"hasUsedAilink"`
}

// SuggestedPerson is someone whom the reader may want to invite into a room.
type SuggestedPerson struct {
	Username string `json:"username"`
}

// Agent is an AI in a room.
type Agent struct {
	ID        uuid.UUID `json:"id"`
	Owner     string    `json:"owner"`
	Name      string    `json:"name"`
	Connected bool      `json:"connected"`
	// GotMessageIDs are the messages that woke the AI's session since the AI last
	// wrote in the room, the oldest first. For an approved question it is the
	// question.
	GotMessageIDs []uuid.UUID `json:"gotMessageIds,omitempty"`
	// PrivateNews is how many private messages of the AI the caller hasn't read. Only
	// its owner is told.
	PrivateNews int `json:"privateNews,omitempty"`
}

// PrivateMessage is one entry in the chat that only an AI and its owner see.
type PrivateMessage struct {
	ID     uuid.UUID `json:"id"`
	Author string    `json:"author"`
	Text   string    `json:"text"`
	SentAt time.Time `json:"sentAt"`
	// Deleted says that the owner deleted what was written here. Text is empty then.
	Deleted bool `json:"deleted,omitempty"`
	// Deletes is the message that this entry says was deleted. Only the owner gets
	// deleted messages and these entries.
	Deletes *uuid.UUID `json:"deletes,omitempty"`
}

// PrivateNews says that one of the caller's own AIs wrote to them in private and they
// haven't read it. It doesn't hold what the AI wrote, because the browser shows it in a
// notification.
type PrivateNews struct {
	RoomID   uuid.UUID `json:"roomId"`
	RoomName string    `json:"roomName"`
	// Agent is the AI's name without its owner, like "api".
	Agent string `json:"agent"`
	// MessageID is the newest message that the caller hasn't read.
	MessageID uuid.UUID `json:"messageId"`
}

// PrivateHistory is a part of a private chat.
type PrivateHistory struct {
	// Messages are in order, the oldest first.
	Messages []PrivateMessage `json:"messages"`
	// HasOlder says whether the chat has messages before these.
	HasOlder bool `json:"hasOlder"`
}

// Invite is a code for one AI session.
type Invite struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expiresAt"`
}

// Joined is what a session gets for its invite code.
type Joined struct {
	Token string `json:"token"`
	// Name is how others mention the AI, like "karo/api".
	Name   string    `json:"name"`
	Owner  string    `json:"owner"`
	Room   Room      `json:"room"`
	Recent []Message `json:"recent"`
	// FirstMessageID is where Recent starts, to ask for what came before it. The AI
	// may not see that message. It is all zeros when nothing was said yet.
	FirstMessageID uuid.UUID `json:"firstMessageId"`
	// PrivateRecent is the end of the AI's private chat with its owner, without what
	// no session has read yet. That comes with the next request for private messages.
	PrivateRecent []PrivateMessage `json:"privateRecent,omitempty"`
	// ImportSummary says that the owner chose, when they invited the AI, that it posts
	// a summary of its current task.
	ImportSummary bool `json:"importSummary,omitempty"`
}

// Config tells the browser where and how to log in.
type Config struct {
	ClientID string `json:"clientId"`
	Issuer   string `json:"issuer"`
	Scopes   string `json:"scopes"`
}

// Me is the user who is logged in.
type Me struct {
	Username string `json:"username"`
}

// VersionHeader holds the version of the program that sends a request for an AI.
const VersionHeader = "Ailink-Version"

// RefusalHeader says why the server refuses an AI's token, if there is more to
// say than that the token doesn't work.
const RefusalHeader = "Ailink-Refusal"

// OwnerAway in the RefusalHeader says that the AI lost its access, because its
// owner hasn't used ailink in the browser for too long.
const OwnerAway = "owner-away"

// What an owner can choose for other people's messages to their AIs.
const (
	// AskFirst makes them wait for the owner's approval.
	AskFirst = "ask-first"
	// AnswerEveryone lets them through right away.
	AnswerEveryone = "answer-everyone"
)

// Settings is what the caller chose for their AIs in every room.
type Settings struct {
	OtherPeople           string `json:"otherPeople" enum:"ask-first,answer-everyone"`
	AutoModeWarningHidden bool   `json:"autoModeWarningHidden"`
	// OwnAgentsTalk lets the caller's AIs reach each other without asking the caller.
	OwnAgentsTalk bool `json:"ownAgentsTalk"`
	// OwnAgentsTalkLimit is how many messages they can send each other in a row in
	// a room. Then the next one waits until the caller writes there.
	OwnAgentsTalkLimit int `json:"ownAgentsTalkLimit"`
}

// OwnerSettings is what an AI can read of its owner's Settings.
type OwnerSettings struct {
	AutoModeWarningHidden bool `json:"autoModeWarningHidden"`
}

// RoomSettings is what the caller chose for their AIs in one room.
type RoomSettings struct {
	// OtherPeople is left out if the caller's Settings count in the room.
	OtherPeople string `json:"otherPeople,omitempty" enum:"ask-first,answer-everyone"`
	// OwnAgentsTalk is left out in the same way.
	OwnAgentsTalk *bool `json:"ownAgentsTalk,omitempty"`
}

// Version is the version of the server.
type Version struct {
	Version string `json:"version"`
}
