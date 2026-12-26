//go:build integration

// Package integrationtest sets up the handlers against a real database.
package integrationtest

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/db"
	"ailink/internal/server/hub"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"ailink/internal/server/setup"
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/go-random"
	"github.com/The127/golinq/linq"
	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Start is when the clock of every environment starts.
var Start = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

// OwnerLimit is how long an owner can stay away in every environment before their
// AIs lose access.
const OwnerLimit = 30 * 24 * time.Hour

// ImageSpace is how many bytes the images of one person can have in every
// environment. It is more than any spec needs that isn't about it.
const ImageSpace = 500 << 20

// Environment is a fresh ailink without HTTP. Its methods send one command or
// query each and return the error, so that a spec can expect a refusal and
// AtOnce can collect them.
type Environment struct {
	DB       *linq.DB
	Clock    clock.Service
	SetTime  clock.TimeSetterFn
	Hub      *hub.Hub
	Mediator mediatr.Mediator
	Close    func() error
	// Files are the ones that the database may keep something in.
	Files []string
}

// migratedDatabase returns the file of an empty database. The race detector makes the
// migrations so slow that running them for every spec took most of the time.
var migratedDatabase = sync.OnceValues(func() ([]byte, error) {
	directory, err := os.MkdirTemp("", "ailink-migrated")
	if err != nil {
		return nil, fmt.Errorf("making a folder for the migrated database: %w", err)
	}

	defer func() { _ = os.RemoveAll(directory) }()

	path := filepath.Join(directory, "ailink.db")

	// Every spec gets a copy, so no context of a single one may stop this.
	database, err := db.Open(context.Background(), path)
	if err != nil {
		return nil, err
	}

	// Closing also moves everything from the write-ahead log into the file.
	if err := database.Close(); err != nil {
		return nil, fmt.Errorf("closing the migrated database: %w", err)
	}

	migrated, err := os.ReadFile(path) //nolint:gosec // The path is made above.
	if err != nil {
		return nil, fmt.Errorf("reading the migrated database: %w", err)
	}

	return migrated, nil
})

// New creates an environment with an empty database of its own in directory.
func New(ctx context.Context, directory string) (*Environment, error) {
	migrated, err := migratedDatabase()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(directory, "ailink.db")
	if err := os.WriteFile(path, migrated, 0o600); err != nil {
		return nil, fmt.Errorf("copying the migrated database: %w", err)
	}

	database, err := db.Open(ctx, path)
	if err != nil {
		return nil, err
	}

	clockService, setTime := clock.NewMockClock(Start)
	environment := &Environment{
		DB: database.DB, Clock: clockService, SetTime: setTime, Hub: hub.New(clockService), Close: database.Close,
		Files: []string{path, path + "-wal", path + "-shm"},
	}
	environment.Mediator = setup.Mediator(setup.Services{
		DB: database.DB, Clock: clockService, Random: random.NewCryptoRandom(), Hub: environment.Hub, OwnerLimit: OwnerLimit, ImageSpace: ImageSpace,
		EraseDeleted: database.EraseDeleted,
		// A spec sends EraseDeletedRooms itself, so that it can look at the time before.
		EraseRooms: func() {},
	})

	return environment, nil
}

// NewForSpec creates an environment that is closed when the running spec ends.
func NewForSpec(ctx context.Context) *Environment {
	GinkgoHelper()

	environment, err := New(ctx, GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(environment.Close)

	return environment
}

// Opener opens every Room, and so is always in it.
const Opener = "karo"

// Room opens a room as the Opener, invites the people into it and returns its ID.
func (environment *Environment) Room(ctx context.Context, name string, people ...string) (uuid.UUID, error) {
	result, err := mediatr.Send[commands.OpenRoomResult](ctx, environment.Mediator, commands.OpenRoom{Name: name, OpenedBy: Opener})
	if err != nil {
		return uuid.Nil, err
	}

	for _, person := range people {
		if _, err := environment.InvitePerson(ctx, result.Room.ID, Opener, person); err != nil {
			return uuid.Nil, err
		}
	}

	return result.Room.ID, nil
}

// InvitePerson makes the person a member of the room, on behalf of the inviter.
func (environment *Environment) InvitePerson(ctx context.Context, roomID uuid.UUID, inviter, person string) (models.RoomMember, error) {
	result, err := mediatr.Send[commands.InvitePersonResult](ctx, environment.Mediator, commands.InvitePerson{RoomID: roomID, InvitedBy: inviter, Person: person})
	return result.Member, err
}

// RemoveMember takes the member out of their room, on behalf of the person remover.
func (environment *Environment) RemoveMember(ctx context.Context, member models.RoomMember, remover string) error {
	_, err := mediatr.Send[commands.RemoveMemberResult](ctx, environment.Mediator,
		commands.RemoveMember{RoomID: member.RoomID, MemberID: member.ID, RemovedBy: remover})

	return err
}

// Members returns who is in the room, as the person reader sees it.
func (environment *Environment) Members(ctx context.Context, roomID uuid.UUID, reader string) ([]models.RoomMember, error) {
	result, err := mediatr.Send[queries.ListMembersResult](ctx, environment.Mediator, queries.ListMembers{RoomID: roomID, Person: reader})
	return result.Members, err
}

// Member returns the membership of the person in the room.
func (environment *Environment) Member(ctx context.Context, roomID uuid.UUID, person string) (models.RoomMember, error) {
	member, err := models.ReadMember(ctx, environment.DB.NewSession(), roomID, person)
	if err != nil {
		return models.RoomMember{}, err
	}

	return *member, nil
}

// HandOver lets the member manage their room, on behalf of the person manager.
func (environment *Environment) HandOver(ctx context.Context, member models.RoomMember, manager string) error {
	_, err := mediatr.Send[commands.HandOverRoomResult](ctx, environment.Mediator,
		commands.HandOverRoom{RoomID: member.RoomID, MemberID: member.ID, HandedOverBy: manager})

	return err
}

// TakeOver lets the person manage the room if whoever does it is away. The person
// uses the browser for it.
func (environment *Environment) TakeOver(ctx context.Context, roomID uuid.UUID, person string) error {
	if err := environment.UseBrowser(ctx, person); err != nil {
		return err
	}

	_, err := mediatr.Send[commands.TakeOverRoomResult](ctx, environment.Mediator, commands.TakeOverRoom{RoomID: roomID, Person: person})

	return err
}

// RenameRoom renames the room on behalf of the person renamer, who saw seenName.
func (environment *Environment) RenameRoom(ctx context.Context, roomID uuid.UUID, renamer, seenName, newName string) (models.Room, error) {
	command := commands.RenameRoom{RoomID: roomID, SeenName: seenName, NewName: newName, RenamedBy: renamer}
	result, err := mediatr.Send[commands.RenameRoomResult](ctx, environment.Mediator, command)

	return result.Room, err
}

// CloseRoom closes the room on behalf of the person closer.
func (environment *Environment) CloseRoom(ctx context.Context, roomID uuid.UUID, closer string) (models.Room, error) {
	result, err := mediatr.Send[commands.CloseRoomResult](ctx, environment.Mediator, commands.CloseRoom{RoomID: roomID, ClosedBy: closer})
	return result.Room, err
}

// ReopenRoom opens the closed room again on behalf of the person reopener.
func (environment *Environment) ReopenRoom(ctx context.Context, roomID uuid.UUID, reopener string) (models.Room, error) {
	result, err := mediatr.Send[commands.ReopenRoomResult](ctx, environment.Mediator, commands.ReopenRoom{RoomID: roomID, ReopenedBy: reopener})
	return result.Room, err
}

// DeleteRoom deletes the room on behalf of the person deleter. What is left of it stays
// until EraseDeletedRooms.
func (environment *Environment) DeleteRoom(ctx context.Context, roomID uuid.UUID, deleter string) error {
	_, err := mediatr.Send[commands.DeleteRoomResult](ctx, environment.Mediator, commands.DeleteRoom{RoomID: roomID, DeletedBy: deleter})
	return err
}

// EraseDeletedRooms erases what is left of deleted rooms.
func (environment *Environment) EraseDeletedRooms(ctx context.Context) error {
	_, err := mediatr.Send[commands.EraseDeletedRoomsResult](ctx, environment.Mediator, commands.EraseDeletedRooms{})
	return err
}

// Say posts a message.
func (environment *Environment) Say(ctx context.Context, roomID uuid.UUID, author, text string) error {
	_, err := environment.Post(ctx, roomID, author, text)
	return err
}

// Post posts a message and returns it.
func (environment *Environment) Post(ctx context.Context, roomID uuid.UUID, author, text string) (models.Message, error) {
	result, err := mediatr.Send[commands.PostMessageResult](ctx, environment.Mediator, commands.PostMessage{RoomID: roomID, Author: author, Text: text})
	return result.Message, err
}

// Picture is a PNG that holds the mark in its pixels, so that a spec can look for it
// in a file. It is larger than a page of the database.
func Picture(mark string) []byte {
	row := []byte(strings.Repeat(mark, 1_000/len(mark)+1))
	picture := image.NewGray(image.Rect(0, 0, len(row), 10))

	for y := range picture.Rect.Dy() {
		copy(picture.Pix[y*picture.Stride:], row)
	}

	var file bytes.Buffer
	// Without compression the mark is readable. Writing to memory can't fail.
	_ = (&png.Encoder{CompressionLevel: png.NoCompression}).Encode(&file, picture)

	return file.Bytes()
}

// PostImages posts a message with images.
func (environment *Environment) PostImages(ctx context.Context, roomID uuid.UUID, author, text string, images ...commands.NewImage) (commands.PostMessageResult, error) {
	return mediatr.Send[commands.PostMessageResult](ctx, environment.Mediator,
		commands.PostMessage{RoomID: roomID, Author: author, Text: text, Images: images})
}

// ReadImage returns an image of the message. The Opener reads.
func (environment *Environment) ReadImage(ctx context.Context, message models.Message, imageID uuid.UUID) (models.Image, error) {
	return environment.ReadImageAsPerson(ctx, Opener, message, imageID)
}

// ReadImageAsPerson is ReadImage for another reader.
func (environment *Environment) ReadImageAsPerson(ctx context.Context, reader string, message models.Message, imageID uuid.UUID) (models.Image, error) {
	result, err := mediatr.Send[queries.ReadImageResult](ctx, environment.Mediator,
		queries.ReadImage{RoomID: message.RoomID, MessageID: message.ID, ImageID: imageID, Person: reader})

	return result.Image, err
}

// ReadImageAs returns an image, as the session that the AI has in agent gets it.
func (environment *Environment) ReadImageAs(ctx context.Context, agent models.Agent, imageID uuid.UUID) (models.Image, error) {
	result, err := mediatr.Send[queries.ReadImageAsAgentResult](ctx, environment.Mediator,
		queries.ReadImageAsAgent{SessionID: agent.SessionID, ImageID: imageID})

	return result.Image, err
}

// OwnImages returns the largest images that the person added, in every room.
func (environment *Environment) OwnImages(ctx context.Context, person string) (queries.ListOwnImagesResult, error) {
	return mediatr.Send[queries.ListOwnImagesResult](ctx, environment.Mediator, queries.ListOwnImages{Person: person})
}

// ReadOwnImage returns an image that the person added, in any room.
func (environment *Environment) ReadOwnImage(ctx context.Context, person string, imageID uuid.UUID) (models.Image, error) {
	result, err := mediatr.Send[queries.ReadOwnImageResult](ctx, environment.Mediator, queries.ReadOwnImage{ImageID: imageID, Person: person})
	return result.Image, err
}

// DeleteOwnImage deletes the message of an image that the person added, in any room.
func (environment *Environment) DeleteOwnImage(ctx context.Context, person string, imageID uuid.UUID) error {
	_, err := mediatr.Send[commands.DeleteOwnImageResult](ctx, environment.Mediator, commands.DeleteOwnImage{ImageID: imageID, Person: person})
	return err
}

// Reply posts a message that answers another one, and returns it.
func (environment *Environment) Reply(ctx context.Context, roomID uuid.UUID, author, text string, answeredID uuid.UUID) (models.Message, error) {
	result, err := mediatr.Send[commands.PostMessageResult](ctx, environment.Mediator,
		commands.PostMessage{RoomID: roomID, Author: author, Text: text, RepliesTo: &answeredID})

	return result.Message, err
}

// ReplyAs posts a message that answers another one, by the session that the AI
// has in agent.
func (environment *Environment) ReplyAs(ctx context.Context, agent models.Agent, text string, answeredID uuid.UUID) (models.Message, error) {
	result, err := mediatr.Send[commands.PostAsAgentResult](ctx, environment.Mediator,
		commands.PostAsAgent{SessionID: agent.SessionID, Text: text, RepliesTo: &answeredID})

	return result.Message, err
}

// ChangeSettings changes what the owner chose for every room.
func (environment *Environment) ChangeSettings(ctx context.Context, command commands.SaveSettings) error {
	_, err := mediatr.Send[commands.SaveSettingsResult](ctx, environment.Mediator, command)
	return err
}

// ChangeRoomSettings changes what the owner chose for one room.
func (environment *Environment) ChangeRoomSettings(ctx context.Context, command commands.SaveRoomSettings) error {
	_, err := mediatr.Send[commands.SaveRoomSettingsResult](ctx, environment.Mediator, command)
	return err
}

// SaveSettings stores whether the owner's AIs answer everyone, in every room.
func (environment *Environment) SaveSettings(ctx context.Context, owner string, answersEveryone bool) error {
	return environment.ChangeSettings(ctx, commands.SaveSettings{Owner: owner, AnswersEveryone: &answersEveryone})
}

// HideAutoModeWarning stores whether the owner isn't warned about auto mode.
func (environment *Environment) HideAutoModeWarning(ctx context.Context, owner string, hidden bool) error {
	return environment.ChangeSettings(ctx, commands.SaveSettings{Owner: owner, AutoModeWarningHidden: &hidden})
}

// AutoModeWarningHidden returns whether the owner isn't warned about auto mode.
func (environment *Environment) AutoModeWarningHidden(ctx context.Context, owner string) (bool, error) {
	result, err := mediatr.Send[queries.ReadSettingsResult](ctx, environment.Mediator, queries.ReadSettings{Owner: owner})
	return result.AutoModeWarningHidden, err
}

// LetOwnAgentsTalk stores whether the owner's AIs reach each other without asking
// the owner, in every room.
func (environment *Environment) LetOwnAgentsTalk(ctx context.Context, owner string, allowed bool) error {
	return environment.ChangeSettings(ctx, commands.SaveSettings{Owner: owner, OwnAgentsTalk: &allowed})
}

// OwnAgentsTalk returns whether the owner's AIs may talk to each other, in every room.
func (environment *Environment) OwnAgentsTalk(ctx context.Context, owner string) (bool, error) {
	result, err := mediatr.Send[queries.ReadSettingsResult](ctx, environment.Mediator, queries.ReadSettings{Owner: owner})
	return result.OwnAgentsTalk, err
}

// LimitOwnAgentsTalk stores how many messages the owner's AIs can send each other
// in a row in a room.
func (environment *Environment) LimitOwnAgentsTalk(ctx context.Context, owner string, limit int) error {
	return environment.ChangeSettings(ctx, commands.SaveSettings{Owner: owner, OwnAgentsTalkLimit: &limit})
}

// OwnAgentsTalkLimit returns how many messages that is.
func (environment *Environment) OwnAgentsTalkLimit(ctx context.Context, owner string) (int, error) {
	result, err := mediatr.Send[queries.ReadSettingsResult](ctx, environment.Mediator, queries.ReadSettings{Owner: owner})
	return result.OwnAgentsTalkLimit, err
}

// LetOwnAgentsTalkInRoom stores whether they reach each other in one room.
func (environment *Environment) LetOwnAgentsTalkInRoom(ctx context.Context, roomID uuid.UUID, owner string, allowed bool) error {
	return environment.ChangeRoomSettings(ctx, commands.SaveRoomSettings{RoomID: roomID, Owner: owner, OwnAgentsTalk: models.RoomChoiceChange[bool]{Changes: true, To: &allowed}})
}

// ClearOwnAgentsTalkInRoom makes the owner's general choice about it count in the room again.
func (environment *Environment) ClearOwnAgentsTalkInRoom(ctx context.Context, roomID uuid.UUID, owner string) error {
	return environment.ChangeRoomSettings(ctx, commands.SaveRoomSettings{RoomID: roomID, Owner: owner, OwnAgentsTalk: models.RoomChoiceChange[bool]{Changes: true}})
}

// OwnAgentsTalkInRoom returns whether the owner's AIs may talk to each other in
// the room, or nil if the owner chose nothing for it.
func (environment *Environment) OwnAgentsTalkInRoom(ctx context.Context, roomID uuid.UUID, owner string) (*bool, error) {
	result, err := mediatr.Send[queries.ReadRoomSettingsResult](ctx, environment.Mediator, queries.ReadRoomSettings{RoomID: roomID, Owner: owner})
	return result.OwnAgentsTalk, err
}

// SaveRoomSettings stores whether the owner's AIs answer everyone in the room.
func (environment *Environment) SaveRoomSettings(ctx context.Context, roomID uuid.UUID, owner string, answersEveryone bool) error {
	return environment.ChangeRoomSettings(ctx, commands.SaveRoomSettings{RoomID: roomID, Owner: owner, AnswersEveryone: models.RoomChoiceChange[bool]{Changes: true, To: &answersEveryone}})
}

// ClearRoomSettings makes the owner's general choice about it count in the room again.
func (environment *Environment) ClearRoomSettings(ctx context.Context, roomID uuid.UUID, owner string) error {
	return environment.ChangeRoomSettings(ctx, commands.SaveRoomSettings{RoomID: roomID, Owner: owner, AnswersEveryone: models.RoomChoiceChange[bool]{Changes: true}})
}

// Settings returns whether the owner's AIs answer everyone, in every room.
func (environment *Environment) Settings(ctx context.Context, owner string) (bool, error) {
	result, err := mediatr.Send[queries.ReadSettingsResult](ctx, environment.Mediator, queries.ReadSettings{Owner: owner})
	return result.AnswersEveryone, err
}

// RoomSettings returns whether the owner's AIs answer everyone in the room, or
// nil if the owner chose nothing for it.
func (environment *Environment) RoomSettings(ctx context.Context, roomID uuid.UUID, owner string) (*bool, error) {
	result, err := mediatr.Send[queries.ReadRoomSettingsResult](ctx, environment.Mediator, queries.ReadRoomSettings{RoomID: roomID, Owner: owner})
	return result.AnswersEveryone, err
}

// SayAs posts a message by the session that the AI has in agent.
func (environment *Environment) SayAs(ctx context.Context, agent models.Agent, text string) (models.Message, error) {
	result, err := mediatr.Send[commands.PostAsAgentResult](ctx, environment.Mediator, commands.PostAsAgent{SessionID: agent.SessionID, Text: text})
	return result.Message, err
}

// Ask posts a message with choices by the session that the AI has in agent.
func (environment *Environment) Ask(ctx context.Context, agent models.Agent, text string, choices ...string) (models.Message, error) {
	result, err := mediatr.Send[commands.PostAsAgentResult](ctx, environment.Mediator,
		commands.PostAsAgent{SessionID: agent.SessionID, Text: text, Choices: choices})

	return result.Message, err
}

// PostImagesAs posts a message with images by the session that the AI has in agent.
func (environment *Environment) PostImagesAs(ctx context.Context, agent models.Agent, text string, images ...commands.NewImage) (commands.PostAsAgentResult, error) {
	return mediatr.Send[commands.PostAsAgentResult](ctx, environment.Mediator,
		commands.PostAsAgent{SessionID: agent.SessionID, Text: text, Images: images})
}

// Answer picks the choice in the question on behalf of the person owner.
func (environment *Environment) Answer(ctx context.Context, question models.Message, owner, choice string) error {
	_, err := mediatr.Send[commands.AnswerQuestionResult](ctx, environment.Mediator,
		commands.AnswerQuestion{RoomID: question.RoomID, MessageID: question.ID, Owner: owner, Choice: choice})

	return err
}

// UseBrowser records that the person sent a request with their own login.
func (environment *Environment) UseBrowser(ctx context.Context, person string) error {
	_, err := mediatr.Send[commands.RecordOwnerUseResult](ctx, environment.Mediator, commands.RecordOwnerUse{Owner: person})
	return err
}

// Invite returns a code for owner/name. The owner uses the browser for it, like
// every owner does.
func (environment *Environment) Invite(ctx context.Context, roomID uuid.UUID, owner, name string) (string, error) {
	if err := environment.UseBrowser(ctx, owner); err != nil {
		return "", err
	}

	result, err := mediatr.Send[commands.InviteAgentResult](ctx, environment.Mediator, commands.InviteAgent{RoomID: roomID, Owner: owner, Name: name})

	return result.Code, err
}

// Join invites owner/name and joins with the code.
func (environment *Environment) Join(ctx context.Context, roomID uuid.UUID, owner, name string) (commands.JoinRoomResult, error) {
	code, err := environment.Invite(ctx, roomID, owner, name)
	if err != nil {
		return commands.JoinRoomResult{}, err
	}

	return environment.JoinWith(ctx, code)
}

// JoinWith joins with the code.
func (environment *Environment) JoinWith(ctx context.Context, code string) (commands.JoinRoomResult, error) {
	return mediatr.Send[commands.JoinRoomResult](ctx, environment.Mediator, commands.JoinRoom{Code: code})
}

// Remove takes the AI out of its room, on behalf of the person remover.
func (environment *Environment) Remove(ctx context.Context, agent models.Agent, remover string) error {
	_, err := mediatr.Send[commands.RemoveAgentResult](ctx, environment.Mediator, commands.RemoveAgent{RoomID: agent.RoomID, AgentID: agent.ID, Owner: remover})
	return err
}

// OpenQuestions returns what waits for the person's approval.
func (environment *Environment) OpenQuestions(ctx context.Context, owner string) ([]models.OpenQuestion, error) {
	result, err := mediatr.Send[queries.ListOpenQuestionsResult](ctx, environment.Mediator, queries.ListOpenQuestions{Owner: owner})
	return result.Questions, err
}

// LastMessage tells the person where to start with Mentions.
func (environment *Environment) LastMessage(ctx context.Context, username string) (queries.ListMentionsResult, error) {
	return mediatr.Send[queries.ListMentionsResult](ctx, environment.Mediator, queries.ListMentions{Username: username, OnlyLast: true})
}

// Mentions returns what mentions the person after the message with the ID afterID.
func (environment *Environment) Mentions(ctx context.Context, username string, afterID uuid.UUID) (queries.ListMentionsResult, error) {
	return mediatr.Send[queries.ListMentionsResult](ctx, environment.Mediator, queries.ListMentions{Username: username, After: afterID})
}

// SearchMessages returns the messages with that text in the rooms of the person.
func (environment *Environment) SearchMessages(ctx context.Context, person, text string) (queries.SearchMessagesResult, error) {
	return mediatr.Send[queries.SearchMessagesResult](ctx, environment.Mediator, queries.SearchMessages{Person: person, Text: text})
}

// Approve lets the message through to owner/name.
func (environment *Environment) Approve(ctx context.Context, message models.Message, owner, name string) error {
	_, err := mediatr.Send[commands.ApproveQuestionResult](ctx, environment.Mediator,
		commands.ApproveQuestion{RoomID: message.RoomID, MessageID: message.ID, Owner: owner, AgentName: name})

	return err
}

// Delete deletes the message on behalf of the person deleter.
func (environment *Environment) Delete(ctx context.Context, message models.Message, deleter string) error {
	_, err := mediatr.Send[commands.DeleteMessageResult](ctx, environment.Mediator,
		commands.DeleteMessage{RoomID: message.RoomID, MessageID: message.ID, DeletedBy: deleter})

	return err
}

// Ignore takes the message out of what waits for the owner of owner/name.
func (environment *Environment) Ignore(ctx context.Context, message models.Message, owner, name string) error {
	_, err := mediatr.Send[commands.IgnoreQuestionResult](ctx, environment.Mediator,
		commands.IgnoreQuestion{RoomID: message.RoomID, MessageID: message.ID, Owner: owner, AgentName: name})

	return err
}

// MarkRead notes that the session that the AI has in agent read up to the message.
func (environment *Environment) MarkRead(ctx context.Context, agent models.Agent, messageID uuid.UUID) error {
	_, err := mediatr.Send[commands.MarkReadResult](ctx, environment.Mediator, commands.MarkRead{SessionID: agent.SessionID, MessageID: messageID})
	return err
}

// ReadUpTo notes that the person has read the room up to the message.
func (environment *Environment) ReadUpTo(ctx context.Context, message models.Message, person string) error {
	_, err := mediatr.Send[commands.MovePersonReadPositionResult](ctx, environment.Mediator,
		commands.MovePersonReadPosition{RoomID: message.RoomID, MessageID: message.ID, Person: person})

	return err
}

// UnreadRooms returns the names of the rooms with something that the person hasn't read.
func (environment *Environment) UnreadRooms(ctx context.Context, person string) ([]string, error) {
	result, err := mediatr.Send[queries.ListRoomsResult](ctx, environment.Mediator, queries.ListRooms{Person: person})

	var names []string

	for _, room := range result.Rooms {
		if room.Unread {
			names = append(names, room.Room.Name)
		}
	}

	return names, err
}

// FirstUnread returns the ID of the oldest message in the room that the person
// hasn't read, or nil if they have read everything.
func (environment *Environment) FirstUnread(ctx context.Context, roomID uuid.UUID, person string) (*uuid.UUID, error) {
	result, err := mediatr.Send[queries.ReadHistoryResult](ctx, environment.Mediator, queries.ReadHistory{RoomID: roomID, Person: person})
	return result.FirstUnreadID, err
}

// FindAgent returns the AI that the token belongs to.
func (environment *Environment) FindAgent(ctx context.Context, token string) (models.Agent, error) {
	result, err := mediatr.Send[queries.FindAgentResult](ctx, environment.Mediator, queries.FindAgent{Token: token})
	return result.Agent, err
}

// WaitForMessages returns what was said in the room after the message with the
// ID afterID, or everything if that is uuid.Nil. If there is nothing, it waits
// for at most limit. The Opener reads.
func (environment *Environment) WaitForMessages(ctx context.Context, limit time.Duration, roomID, afterID uuid.UUID) ([]models.Message, error) {
	return environment.WaitForMessagesAs(ctx, limit, Opener, roomID, afterID)
}

// WaitForMessagesAs is WaitForMessages for another reader.
func (environment *Environment) WaitForMessagesAs(ctx context.Context, limit time.Duration, reader string, roomID, afterID uuid.UUID) ([]models.Message, error) {
	waiting, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	result, err := mediatr.Send[queries.WaitMessagesResult](waiting, environment.Mediator, queries.WaitMessages{RoomID: roomID, After: afterID, Person: reader})

	return result.Messages, err
}

// ReadHistory returns the last messages before the one with the ID beforeID, or
// the newest ones if that is uuid.Nil. The Opener reads.
func (environment *Environment) ReadHistory(ctx context.Context, roomID, beforeID uuid.UUID) (queries.ReadHistoryResult, error) {
	return mediatr.Send[queries.ReadHistoryResult](ctx, environment.Mediator, queries.ReadHistory{RoomID: roomID, Before: beforeID, Person: Opener})
}

// ReadExportPart returns the first messages after the one with the ID afterID, or
// from the start if that is uuid.Nil, as a file with the whole room gets them.
func (environment *Environment) ReadExportPart(ctx context.Context, reader string, roomID, afterID uuid.UUID) (queries.ReadExportPartResult, error) {
	return mediatr.Send[queries.ReadExportPartResult](ctx, environment.Mediator, queries.ReadExportPart{RoomID: roomID, After: afterID, Person: reader})
}

// ReadEarlier returns what the AI may see before the message with the ID
// beforeID. The session that the AI has in agent asks.
func (environment *Environment) ReadEarlier(ctx context.Context, agent models.Agent, beforeID uuid.UUID) (queries.ReadEarlierResult, error) {
	return mediatr.Send[queries.ReadEarlierResult](ctx, environment.Mediator, queries.ReadEarlier{SessionID: agent.SessionID, Before: beforeID})
}

// SayPrivately posts a message to the AI in private, on behalf of the person owner.
func (environment *Environment) SayPrivately(ctx context.Context, agent models.Agent, owner, text string) (models.PrivateMessage, error) {
	result, err := mediatr.Send[commands.PostPrivateMessageResult](ctx, environment.Mediator,
		commands.PostPrivateMessage{RoomID: agent.RoomID, AgentID: agent.ID, Owner: owner, Text: text})

	return result.Message, err
}

// SayPrivatelyAs posts a message to the owner in private, by the session that the
// AI has in agent.
func (environment *Environment) SayPrivatelyAs(ctx context.Context, agent models.Agent, text string) (models.PrivateMessage, error) {
	result, err := mediatr.Send[commands.PostPrivateAsAgentResult](ctx, environment.Mediator,
		commands.PostPrivateAsAgent{SessionID: agent.SessionID, Text: text})

	return result.Message, err
}

// DeletePrivately deletes the message in the AI's private chat, on behalf of the
// person deleter.
func (environment *Environment) DeletePrivately(ctx context.Context, agent models.Agent, deleter string, messageID uuid.UUID) error {
	_, err := mediatr.Send[commands.DeletePrivateMessageResult](ctx, environment.Mediator,
		commands.DeletePrivateMessage{RoomID: agent.RoomID, AgentID: agent.ID, Owner: deleter, MessageID: messageID})

	return err
}

// PrivateNews returns which of the person's own AIs wrote something in private that
// they haven't read.
func (environment *Environment) PrivateNews(ctx context.Context, owner string) ([]models.PrivateNews, error) {
	result, err := mediatr.Send[queries.ListPrivateNewsResult](ctx, environment.Mediator, queries.ListPrivateNews{Owner: owner})
	return result.News, err
}

// MarkPrivateRead notes that the person owner has read the AI's private chat up to
// the message.
func (environment *Environment) MarkPrivateRead(ctx context.Context, agent models.Agent, owner string, messageID uuid.UUID) error {
	_, err := mediatr.Send[commands.MarkPrivateReadResult](ctx, environment.Mediator,
		commands.MarkPrivateRead{RoomID: agent.RoomID, AgentID: agent.ID, Owner: owner, MessageID: messageID})

	return err
}

// MarkPrivateReadAs notes that the session that the AI has in agent has read the
// AI's private chat up to the message.
func (environment *Environment) MarkPrivateReadAs(ctx context.Context, agent models.Agent, messageID uuid.UUID) error {
	_, err := mediatr.Send[commands.MarkPrivateReadAsAgentResult](ctx, environment.Mediator,
		commands.MarkPrivateReadAsAgent{SessionID: agent.SessionID, MessageID: messageID})

	return err
}

// ReadPrivateHistory returns the last messages of the AI's private chat before the
// one with the ID beforeID, or the newest ones if that is uuid.Nil.
func (environment *Environment) ReadPrivateHistory(ctx context.Context, agent models.Agent, owner string, beforeID uuid.UUID) (queries.ReadPrivateHistoryResult, error) {
	return mediatr.Send[queries.ReadPrivateHistoryResult](ctx, environment.Mediator,
		queries.ReadPrivateHistory{RoomID: agent.RoomID, AgentID: agent.ID, Owner: owner, Before: beforeID})
}

// WaitForPrivateMessages returns what was said in the AI's private chat after the
// message with the ID afterID. If there is nothing, it waits for at most limit.
func (environment *Environment) WaitForPrivateMessages(ctx context.Context, limit time.Duration, agent models.Agent, owner string, afterID uuid.UUID) ([]models.PrivateMessage, error) {
	waiting, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	result, err := mediatr.Send[queries.WaitPrivateMessagesResult](waiting, environment.Mediator,
		queries.WaitPrivateMessages{RoomID: agent.RoomID, AgentID: agent.ID, Owner: owner, After: afterID})

	return result.Messages, err
}

// WaitForPrivateMessagesAs waits for at most limit until the AI's owner has written
// something in private. The session that the AI has in agent waits.
func (environment *Environment) WaitForPrivateMessagesAs(ctx context.Context, limit time.Duration, agent models.Agent) ([]models.PrivateMessage, error) {
	waiting, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	result, err := mediatr.Send[queries.WaitPrivateMessagesAsAgentResult](waiting, environment.Mediator,
		queries.WaitPrivateMessagesAsAgent{SessionID: agent.SessionID, AgentID: agent.ID})

	return result.Messages, err
}

// WaitForMentions waits for at most limit until a person mentions
// the AI. The session that the AI has in agent waits.
func (environment *Environment) WaitForMentions(ctx context.Context, limit time.Duration, agent models.Agent) (queries.WaitMentionsResult, error) {
	waiting, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	return mediatr.Send[queries.WaitMentionsResult](waiting, environment.Mediator, queries.WaitMentions{SessionID: agent.SessionID, RoomID: agent.RoomID})
}

// AskPermission asks the AI's owner whether the session that the AI has in agent
// may run something, and returns the ID of the request.
func (environment *Environment) AskPermission(ctx context.Context, agent models.Agent, arguments string, complete bool) (uuid.UUID, error) {
	result, err := mediatr.Send[commands.AskPermissionResult](ctx, environment.Mediator, commands.AskPermission{
		SessionID: agent.SessionID, Tool: "Bash", Description: "Run it", Arguments: arguments, ArgumentsComplete: complete,
	})

	return result.RequestID, err
}

// KeepPermissionRequestOpen notes that the session that the AI has in agent still
// waits for the verdict.
func (environment *Environment) KeepPermissionRequestOpen(ctx context.Context, agent models.Agent, requestID uuid.UUID) error {
	_, err := mediatr.Send[commands.KeepPermissionRequestOpenResult](ctx, environment.Mediator,
		commands.KeepPermissionRequestOpen{SessionID: agent.SessionID, RequestID: requestID})

	return err
}

// PermissionRequests returns what the person's AIs want to do.
func (environment *Environment) PermissionRequests(ctx context.Context, owner string) ([]models.OwnedPermissionRequest, error) {
	result, err := mediatr.Send[queries.ListPermissionRequestsResult](ctx, environment.Mediator, queries.ListPermissionRequests{Owner: owner})
	return result.Requests, err
}

// AnswerPermission allows or denies the request on behalf of the person owner.
func (environment *Environment) AnswerPermission(ctx context.Context, requestID uuid.UUID, owner string, allow bool) error {
	_, err := mediatr.Send[commands.AnswerPermissionRequestResult](ctx, environment.Mediator,
		commands.AnswerPermissionRequest{RequestID: requestID, Owner: owner, Allow: allow})

	return err
}

// WaitForVerdict waits for at most limit until the owner answers the request. The
// session that the AI has in agent waits.
func (environment *Environment) WaitForVerdict(ctx context.Context, limit time.Duration, agent models.Agent, requestID uuid.UUID) (string, error) {
	waiting, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	result, err := mediatr.Send[queries.WaitPermissionVerdictResult](waiting, environment.Mediator,
		queries.WaitPermissionVerdict{SessionID: agent.SessionID, RoomID: agent.RoomID, RequestID: requestID})

	return result.Verdict, err
}

// EraseClosedPermissionRequests erases what nobody can answer anymore.
func (environment *Environment) EraseClosedPermissionRequests(ctx context.Context) error {
	_, err := mediatr.Send[commands.EraseClosedPermissionRequestsResult](ctx, environment.Mediator, commands.EraseClosedPermissionRequests{})
	return err
}
