// Package setup puts the handlers together.
package setup

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/hub"
	"ailink/internal/server/queries"
	"context"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/go-random"
	"github.com/The127/golinq/linq"
	"github.com/The127/mediatr"
)

// Services is what the handlers work with.
type Services struct {
	DB     *linq.DB
	Clock  clock.Service
	Random random.Service
	Hub    *hub.Hub
	// OwnerLimit is how long an owner can stay away before their AIs lose access
	// and others can take over their rooms.
	OwnerLimit time.Duration
	// ImageSpace is how many bytes all images of one person can have together.
	ImageSpace int
	// SuggestsEveryone says that people who invite someone are suggested everyone who
	// has used ailink, and not only those who share a room with them.
	SuggestsEveryone bool
	// EraseDeleted removes from the files what the database still keeps of deleted rows.
	EraseDeleted func(ctx context.Context) error
	// EraseRooms makes the server send EraseDeletedRooms soon, and doesn't wait for it.
	EraseRooms func()
}

// Mediator registers every command and query handler.
func Mediator(services Services) mediatr.Mediator {
	wakeReadersOnSave(services.DB, services.Hub)

	mediator := mediatr.NewMediator()
	db, clock, random, hub := services.DB, services.Clock, services.Random, services.Hub
	// One generator, so that IDs made in the same millisecond still sort by age.
	idGenerator := uuid.NewGenWithOptions(uuid.WithEpochFunc(clock.Now), uuid.WithRandomReader(random.Reader()))

	// An ID made in the same millisecond as another one counts up from it. With a
	// generator of their own, private messages don't show in the IDs of a room.
	privateIDGenerator := uuid.NewGenWithOptions(uuid.WithEpochFunc(clock.Now), uuid.WithRandomReader(random.Reader()))

	mediatr.RegisterHandler(mediator, commands.NewOpenRoomHandler(db, clock, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewRenameRoomHandler(db, clock, idGenerator, services.EraseDeleted).Handle)
	mediatr.RegisterHandler(mediator, commands.NewCloseRoomHandler(db, clock).Handle)
	mediatr.RegisterHandler(mediator, commands.NewReopenRoomHandler(db).Handle)
	mediatr.RegisterHandler(mediator, commands.NewDeleteRoomHandler(db, services.EraseRooms).Handle)
	mediatr.RegisterHandler(mediator, commands.NewEraseDeletedRoomsHandler(db, services.EraseDeleted).Handle)
	mediatr.RegisterHandler(mediator, commands.NewInvitePersonHandler(db, clock, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewRemoveMemberHandler(db, clock, idGenerator, services.EraseDeleted).Handle)
	mediatr.RegisterHandler(mediator, commands.NewHandOverRoomHandler(db, clock, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewTakeOverRoomHandler(db, clock, idGenerator, services.OwnerLimit).Handle)
	mediatr.RegisterHandler(mediator, commands.NewPostMessageHandler(db, clock, idGenerator, services.ImageSpace).Handle)
	mediatr.RegisterHandler(mediator, commands.NewInviteAgentHandler(db, clock, random, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewJoinRoomHandler(db, clock, random, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewRemoveAgentHandler(db, clock, idGenerator, services.EraseDeleted).Handle)
	mediatr.RegisterHandler(mediator, commands.NewPostAsAgentHandler(db, clock, idGenerator, services.OwnerLimit, services.ImageSpace).Handle)
	mediatr.RegisterHandler(mediator, commands.NewApproveQuestionHandler(db, clock, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewAnswerQuestionHandler(db, clock, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewIgnoreQuestionHandler(db, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewDeleteMessageHandler(db, clock, idGenerator, services.EraseDeleted).Handle)
	mediatr.RegisterHandler(mediator, commands.NewDeleteOwnImageHandler(db, clock, idGenerator, services.EraseDeleted).Handle)
	mediatr.RegisterHandler(mediator, commands.NewMarkReadHandler(db, clock).Handle)
	mediatr.RegisterHandler(mediator, commands.NewMovePersonReadPositionHandler(db, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewPostPrivateMessageHandler(db, clock, privateIDGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewPostPrivateAsAgentHandler(db, clock, privateIDGenerator, services.OwnerLimit).Handle)
	mediatr.RegisterHandler(mediator, commands.NewDeletePrivateMessageHandler(db, clock, privateIDGenerator, services.EraseDeleted).Handle)
	mediatr.RegisterHandler(mediator, commands.NewMarkPrivateReadHandler(db).Handle)
	mediatr.RegisterHandler(mediator, commands.NewMarkPrivateReadAsAgentHandler(db).Handle)
	mediatr.RegisterHandler(mediator, commands.NewRecordOwnerUseHandler(db, clock, services.OwnerLimit).Handle)
	mediatr.RegisterHandler(mediator, commands.NewSaveSettingsHandler(db, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewSaveAutoModeWarningHandler(db, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewSaveRoomSettingsHandler(db, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewClearRoomSettingsHandler(db).Handle)
	mediatr.RegisterHandler(mediator, commands.NewSaveOwnAgentsTalkHandler(db, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewSaveOwnAgentsTalkLimitHandler(db, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewSaveRoomOwnAgentsTalkHandler(db, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewClearRoomOwnAgentsTalkHandler(db).Handle)
	mediatr.RegisterHandler(mediator, commands.NewAskPermissionHandler(db, clock, idGenerator).Handle)
	mediatr.RegisterHandler(mediator, commands.NewKeepPermissionRequestOpenHandler(db, clock).Handle)
	mediatr.RegisterHandler(mediator, commands.NewAnswerPermissionRequestHandler(db, clock, services.EraseDeleted).Handle)
	mediatr.RegisterHandler(mediator, commands.NewEraseClosedPermissionRequestsHandler(db, clock, services.EraseDeleted).Handle)

	mediatr.RegisterHandler(mediator, queries.NewListRoomsHandler(db).Handle)
	mediatr.RegisterHandler(mediator, queries.NewListMembersHandler(db, clock, services.OwnerLimit).Handle)
	mediatr.RegisterHandler(mediator, queries.NewCheckUsernameHandler(db).Handle)
	mediatr.RegisterHandler(mediator, queries.NewSuggestPeopleHandler(db, services.SuggestsEveryone).Handle)
	mediatr.RegisterHandler(mediator, queries.NewListOpenQuestionsHandler(db).Handle)
	mediatr.RegisterHandler(mediator, queries.NewListPermissionRequestsHandler(db, clock).Handle)
	mediatr.RegisterHandler(mediator, queries.NewWaitPermissionVerdictHandler(db, hub, clock, services.OwnerLimit).Handle)
	mediatr.RegisterHandler(mediator, queries.NewListMentionsHandler(db).Handle)
	mediatr.RegisterHandler(mediator, queries.NewSearchMessagesHandler(db).Handle)
	mediatr.RegisterHandler(mediator, queries.NewWaitMessagesHandler(db, hub).Handle)
	mediatr.RegisterHandler(mediator, queries.NewReadHistoryHandler(db).Handle)
	mediatr.RegisterHandler(mediator, queries.NewReadExportPartHandler(db).Handle)
	mediatr.RegisterHandler(mediator, queries.NewReadImageHandler(db).Handle)
	mediatr.RegisterHandler(mediator, queries.NewListOwnImagesHandler(db, services.ImageSpace).Handle)
	mediatr.RegisterHandler(mediator, queries.NewReadOwnImageHandler(db).Handle)
	mediatr.RegisterHandler(mediator, queries.NewReadImageAsAgentHandler(db, clock, services.OwnerLimit).Handle)
	mediatr.RegisterHandler(mediator, queries.NewWaitMentionsHandler(db, hub, clock, services.OwnerLimit).Handle)
	mediatr.RegisterHandler(mediator, queries.NewReadEarlierHandler(db, clock, services.OwnerLimit).Handle)
	mediatr.RegisterHandler(mediator, queries.NewFindAgentHandler(db, clock, services.OwnerLimit).Handle)
	mediatr.RegisterHandler(mediator, queries.NewListAgentsHandler(db, hub, clock).Handle)
	mediatr.RegisterHandler(mediator, queries.NewListPrivateNewsHandler(db).Handle)
	mediatr.RegisterHandler(mediator, queries.NewWaitPrivateMessagesHandler(db, hub).Handle)
	mediatr.RegisterHandler(mediator, queries.NewReadPrivateHistoryHandler(db).Handle)
	mediatr.RegisterHandler(mediator, queries.NewWaitPrivateMessagesAsAgentHandler(db, hub, clock, services.OwnerLimit).Handle)
	mediatr.RegisterHandler(mediator, queries.NewReadSettingsHandler(db).Handle)
	mediatr.RegisterHandler(mediator, queries.NewReadRoomSettingsHandler(db).Handle)

	return mediator
}
