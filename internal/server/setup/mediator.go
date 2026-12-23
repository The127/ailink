// Package setup puts the handlers together.
package setup

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/hub"
	"ailink/internal/server/queries"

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
}

// Mediator registers every command and query handler.
func Mediator(services Services) mediatr.Mediator {
	wakeReadersOnSave(services.DB, services.Hub)

	m := mediatr.NewMediator()
	db, clock, random, hub := services.DB, services.Clock, services.Random, services.Hub
	// One generator, so that IDs made in the same millisecond still sort by age.
	ids := uuid.NewGenWithOptions(uuid.WithEpochFunc(clock.Now), uuid.WithRandomReader(random.Reader()))

	mediatr.RegisterHandler(m, commands.NewOpenRoomHandler(db, clock, ids).Handle)
	mediatr.RegisterHandler(m, commands.NewPostMessageHandler(db, clock, ids).Handle)
	mediatr.RegisterHandler(m, commands.NewInviteAgentHandler(db, clock, random, ids).Handle)
	mediatr.RegisterHandler(m, commands.NewJoinRoomHandler(db, clock, random, ids).Handle)
	mediatr.RegisterHandler(m, commands.NewRemoveAgentHandler(db, clock, ids).Handle)
	mediatr.RegisterHandler(m, commands.NewPostAsAgentHandler(db, clock, ids).Handle)
	mediatr.RegisterHandler(m, commands.NewApproveQuestionHandler(db, clock, ids).Handle)
	mediatr.RegisterHandler(m, commands.NewMarkReadHandler(db).Handle)

	mediatr.RegisterHandler(m, queries.NewListRoomsHandler(db).Handle)
	mediatr.RegisterHandler(m, queries.NewWaitMessagesHandler(db, hub).Handle)
	mediatr.RegisterHandler(m, queries.NewWaitMentionsHandler(db, hub).Handle)
	mediatr.RegisterHandler(m, queries.NewFindAgentHandler(db).Handle)
	mediatr.RegisterHandler(m, queries.NewListAgentsHandler(db, hub).Handle)

	return m
}
