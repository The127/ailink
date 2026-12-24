//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"errors"
	"strconv"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
	"github.com/The127/mediatr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("removing a member", func() {
	var (
		roomID    uuid.UUID
		karo, sam models.RoomMember
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		karo, err = environment.Member(ctx, roomID, "karo")
		Expect(err).NotTo(HaveOccurred())
		sam, err = environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())
	})

	expectNoAgentsAndCodes := func() {
		GinkgoHelper()

		session := environment.DB.NewSession()
		Expect(session.Source[models.Agent]().ToList(ctx)).To(BeEmpty())
		Expect(session.Source[models.Invite]().ToList(ctx)).To(BeEmpty())
	}

	joinWith := func(code string) (commands.JoinRoomResult, error) {
		return mediatr.Send[commands.JoinRoomResult](ctx, environment.Mediator, commands.JoinRoom{Code: code})
	}

	Describe("who may", func() {
		It("is the person, and who manages the room", func() {
			lea, err := environment.InvitePerson(ctx, roomID, "karo", "lea")
			Expect(err).NotTo(HaveOccurred())

			Expect(environment.RemoveMember(ctx, sam, "sam")).To(Succeed())
			Expect(environment.RemoveMember(ctx, lea, "karo")).To(Succeed())

			Expect(environment.Members(ctx, roomID, "karo")).To(HaveExactElements(HaveField("Person", "karo")))
		})

		It("is no other member", func() {
			lea, err := environment.InvitePerson(ctx, roomID, "karo", "lea")
			Expect(err).NotTo(HaveOccurred())

			Expect(environment.RemoveMember(ctx, lea, "sam")).To(MatchError(models.ErrNotYourRoom))
			Expect(environment.RemoveMember(ctx, karo, "sam")).To(MatchError(models.ErrNotYourRoom))
			Expect(environment.Members(ctx, roomID, "karo")).To(HaveLen(3))
		})

		It("is nobody for the person who manages the room", func() {
			Expect(environment.RemoveMember(ctx, karo, "karo")).To(MatchError(models.ErrManagerStays))
			Expect(environment.Members(ctx, roomID, "karo")).To(HaveLen(2))
		})

		It("is nobody outside the room, who gets the same answer as for no room", func() {
			noRoom := sam
			noRoom.RoomID = uuid.Must(uuid.NewV7())

			Expect(environment.RemoveMember(ctx, sam, "lea")).To(Equal(models.ErrNoRoom))
			Expect(environment.RemoveMember(ctx, noRoom, "lea")).To(Equal(models.ErrNoRoom))
		})
	})

	Describe("while the room is passed on", func() {
		It("doesn't let someone leave who manages the room now", func() {
			environment.Meanwhile(func() { Expect(environment.HandOver(ctx, sam, "karo")).To(Succeed()) })

			Expect(environment.RemoveMember(ctx, sam, "sam")).To(MatchError(models.ErrManagerStays))
			Expect(managersOf(roomID)).To(Equal([]string{"sam"}))
		})

		It("removes nobody for someone who doesn't manage the room anymore", func() {
			lea, err := environment.InvitePerson(ctx, roomID, "karo", "lea")
			Expect(err).NotTo(HaveOccurred())
			environment.Meanwhile(func() { Expect(environment.HandOver(ctx, sam, "karo")).To(Succeed()) })

			Expect(environment.RemoveMember(ctx, lea, "karo")).To(MatchError(models.ErrNotYourRoom))
			Expect(environment.Members(ctx, roomID, "sam")).To(HaveLen(3))
		})
	})

	It("is refused for a member of another room", func() {
		otherRoomID, err := environment.Room(ctx, "other", "sam")
		Expect(err).NotTo(HaveOccurred())
		elsewhere, err := environment.Member(ctx, otherRoomID, "sam")
		Expect(err).NotTo(HaveOccurred())

		elsewhere.RoomID = roomID

		Expect(environment.RemoveMember(ctx, elsewhere, "karo")).To(MatchError(models.ErrNoMember))
		Expect(environment.Members(ctx, otherRoomID, "karo")).To(HaveLen(2))
	})

	It("takes their AIs and codes along and nobody else's, and says who left", func() {
		web, err := environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		api, err := environment.Join(ctx, roomID, "karo", "api")
		Expect(err).NotTo(HaveOccurred())
		unused, err := environment.Invite(ctx, roomID, "sam", "cli")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())

		Expect(environment.FindAgent(ctx, web.Token)).Error().To(MatchError(models.ErrNoAgent))
		Expect(environment.FindAgent(ctx, api.Token)).Error().NotTo(HaveOccurred())
		Expect(joinWith(unused)).Error().To(MatchError(models.ErrBadCode))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"sam/web joined", "karo/api joined", "sam/web left", "sam left"}))
	})

	Describe("with a private chat", func() {
		const secret = "hunter2-is-between-us"

		var web commands.JoinRoomResult

		BeforeEach(func() {
			var err error

			web, err = environment.Join(ctx, roomID, "sam", "web")
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.SayPrivately(ctx, web.Agent, "sam", secret)
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.SayPrivatelyAs(ctx, web.Agent, secret)
			Expect(err).NotTo(HaveOccurred())
		})

		It("deletes it, also from the files, and nobody else's", func() {
			api, err := environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())
			_, err = environment.SayPrivately(ctx, api.Agent, "karo", "stay")
			Expect(err).NotTo(HaveOccurred())

			Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())

			expectInNoFile(secret)
			Expect(storedPrivateMessages()).To(Equal(1))
			Expect(privateTexts(api.Agent, "karo")).To(Equal([]string{"stay"}))
		})

		It("starts empty when the person and the AI come back", func() {
			Expect(environment.RemoveMember(ctx, sam, "sam")).To(Succeed())
			_, err := environment.ReadPrivateHistory(ctx, web.Agent, "sam", uuid.Nil)
			Expect(err).To(MatchError(models.ErrNoRoom))

			_, err = environment.InvitePerson(ctx, roomID, "karo", "sam")
			Expect(err).NotTo(HaveOccurred())
			again, err := environment.Join(ctx, roomID, "sam", "web")
			Expect(err).NotTo(HaveOccurred())

			Expect(again.PrivateRecent).To(BeEmpty())
			Expect(privateTexts(again.Agent, "sam")).To(BeEmpty())
			_, err = environment.ReadPrivateHistory(ctx, web.Agent, "sam", uuid.Nil)
			Expect(err).To(MatchError(models.ErrNoAgent))
		})

		It("also deletes a message that is written between reading and saving", func() {
			environment.Meanwhile(func() {
				_, err := environment.SayPrivatelyAs(ctx, web.Agent, "one more thing")
				Expect(err).NotTo(HaveOccurred())
			})

			Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())

			Expect(storedPrivateMessages()).To(BeZero())
			Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"sam/web joined", "sam/web left", "sam left"}))
		})

		It("leaves nothing behind when both write at the same moment", func() {
			errs := integrationtest.AtOnce(21, func(index int) error {
				var err error

				switch {
				case index == 10:
					err = environment.RemoveMember(ctx, sam, "karo")
				case index < 10:
					_, err = environment.SayPrivately(ctx, web.Agent, "sam", secret)
				default:
					_, err = environment.SayPrivatelyAs(ctx, web.Agent, secret)
				}

				return err
			})

			Expect(errs[10]).To(Succeed())
			Expect(errs[:10]).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoRoom))))
			Expect(errs[11:]).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoAgent))))
			Expect(storedPrivateMessages()).To(BeZero())
			expectInNoFile(secret)
		})
	})

	Describe("whose AI waits for a permission", func() {
		var web models.Agent

		BeforeEach(func() {
			joined, err := environment.Join(ctx, roomID, "sam", "web")
			Expect(err).NotTo(HaveOccurred())

			web = joined.Agent
		})

		DescribeTable("closes the request and erases it at once, whoever removes them",
			func(remover string) {
				requestID := askPermission(web)

				Expect(environment.RemoveMember(ctx, sam, remover)).To(Succeed())

				Expect(storedPermissionRequests()).To(BeEmpty())
				expectInNoFile(askedSecret)
				Expect(environment.PermissionRequests(ctx, "sam")).To(BeEmpty())
				Expect(environment.AnswerPermission(ctx, requestID, "sam", true)).To(MatchError(models.ErrNoPermissionRequest))
				expectNoVerdict(web, requestID, models.ErrNoAgent)
			},
			Entry("when they leave", "sam"),
			Entry("when they are removed", "karo"),
		)

		It("leaves that of others alone", func() {
			api := rejoin(roomID)
			kept := askPermission(api)
			askPermission(web)

			Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())

			Expect(environment.PermissionRequests(ctx, "karo")).To(HaveExactElements(HaveField("Request.ID", kept)))
		})

		It("gives nothing to someone who comes back", func() {
			requestID := askPermission(web)

			Expect(environment.RemoveMember(ctx, sam, "sam")).To(Succeed())

			_, err := environment.InvitePerson(ctx, roomID, "karo", "sam")
			Expect(err).NotTo(HaveOccurred())
			again, err := environment.Join(ctx, roomID, "sam", "web")
			Expect(err).NotTo(HaveOccurred())

			Expect(environment.PermissionRequests(ctx, "sam")).To(BeEmpty())
			Expect(environment.AnswerPermission(ctx, requestID, "sam", true)).To(MatchError(models.ErrNoPermissionRequest))
			expectNoVerdict(again.Agent, requestID, models.ErrNoPermissionRequest)
		})

		It("also closes a request that comes between reading and saving", func() {
			environment.Meanwhile(func() { askPermission(web) })

			Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())

			Expect(storedPermissionRequests()).To(BeEmpty())
			expectInNoFile(askedSecret)
		})

		It("doesn't take an answer when they are removed in between", func() {
			requestID := askPermission(web)

			environment.Meanwhile(func() { Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed()) })

			Expect(environment.AnswerPermission(ctx, requestID, "sam", true)).To(MatchError(models.ErrNoPermissionRequest))
			Expect(storedPermissionRequests()).To(BeEmpty())
			expectNoVerdict(web, requestID, models.ErrNoAgent)
		})

		It("leaves nothing behind when it asks and gets answers at the same moment", func() {
			requestID := askPermission(web)

			errs := integrationtest.AtOnce(31, func(index int) error {
				var err error

				switch {
				case index == 10:
					err = environment.RemoveMember(ctx, sam, "karo")
				case index < 10:
					err = environment.AnswerPermission(ctx, requestID, "sam", true)
				case index < 20:
					err = environment.KeepPermissionRequestOpen(ctx, web, requestID)
				default:
					_, err = environment.AskPermission(ctx, web, askedCommand, true)
				}

				return err
			})

			Expect(errs[10]).To(Succeed())
			Expect(errs[:10]).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrAnswered), MatchError(models.ErrNoPermissionRequest))))
			Expect(errs[11:20]).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoPermissionRequest))))
			Expect(errs[20:]).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrNoAgent))))
			Expect(storedPermissionRequests()).To(BeEmpty())
			expectInNoFile(askedSecret)
			expectNoVerdict(web, requestID, models.ErrNoAgent)
		})
	})

	It("says the same with and without a private chat or permission request when the files can't be erased", func() {
		errBusy := errors.New("another program is reading")
		failing := commands.NewRemoveMemberHandler(environment.DB, environment.Clock, uuid.NewGen(), func(context.Context) error { return errBusy })

		for _, prepare := range []func(web models.Agent){
			func(models.Agent) {},
			func(web models.Agent) {
				_, err := environment.SayPrivately(ctx, web, "sam", "between us")
				Expect(err).NotTo(HaveOccurred())
			},
			func(web models.Agent) { askPermission(web) },
		} {
			web, err := environment.Join(ctx, roomID, "sam", "web")
			Expect(err).NotTo(HaveOccurred())
			prepare(web.Agent)

			_, err = failing.Handle(ctx, commands.RemoveMember{RoomID: roomID, MemberID: sam.ID, RemovedBy: "karo"})

			Expect(err).To(And(MatchError(models.ErrMemberChatsNotErased), MatchError(errBusy)))
			expectNoAgentsAndCodes()

			sam, err = environment.InvitePerson(ctx, roomID, "karo", "sam")
			Expect(err).NotTo(HaveOccurred())
		}
	})

	It("leaves the person in their other rooms", func() {
		otherRoomID, err := environment.Room(ctx, "other", "sam")
		Expect(err).NotTo(HaveOccurred())
		web, err := environment.Join(ctx, otherRoomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.RemoveMember(ctx, sam, "sam")).To(Succeed())

		Expect(environment.Say(ctx, otherRoomID, "sam", "still here")).To(Succeed())
		Expect(environment.FindAgent(ctx, web.Token)).Error().NotTo(HaveOccurred())
	})

	It("lets someone who is invited again join again, without their AIs", func() {
		_, err := environment.Join(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.RemoveMember(ctx, sam, "sam")).To(Succeed())

		_, err = environment.InvitePerson(ctx, roomID, "karo", "sam")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.Say(ctx, roomID, "sam", "back")).To(Succeed())
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"sam/web joined", "sam/web left", "sam left", "sam joined", "sam: back"}))
		Expect(environment.RemoveMember(ctx, sam, "karo")).To(MatchError(models.ErrNoMember), "a click on the old entry removes nobody")
	})

	It("records one leave when a member is removed many times at once", func() {
		errs := integrationtest.AtOnce(10, func(int) error { return environment.RemoveMember(ctx, sam, "karo") })

		Expect(errs).To(integrationtest.HaveOneWinner(models.ErrNoMember))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"sam left"}))
	})

	It("keeps no AI that joins between reading and saving", func() {
		code, err := environment.Invite(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())

		var web commands.JoinRoomResult

		environment.Meanwhile(func() {
			var err error

			web, err = joinWith(code)
			Expect(err).NotTo(HaveOccurred())
		})

		Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())

		Expect(environment.FindAgent(ctx, web.Token)).Error().To(MatchError(models.ErrNoAgent))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"sam/web joined", "sam/web left", "sam left"}))
	})

	It("keeps no code that is made between reading and saving", func() {
		environment.Meanwhile(func() {
			_, err := environment.Invite(ctx, roomID, "sam", "web")
			Expect(err).NotTo(HaveOccurred())
		})

		Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())

		expectNoAgentsAndCodes()
	})

	It("lets no AI join whose owner is removed between reading and saving", func() {
		code, err := environment.Invite(ctx, roomID, "sam", "web")
		Expect(err).NotTo(HaveOccurred())
		environment.Meanwhile(func() {
			Expect(environment.RemoveMember(ctx, sam, "karo")).To(Succeed())
		})

		_, err = joinWith(code)

		Expect(err).To(MatchError(models.ErrBadCode))
		Expect(happenedSince(peopleCame, roomID)).To(Equal([]string{"sam left"}))
	})

	It("keeps no AI and no code when all of it happens at once", func() {
		var codes []string

		for index := range 10 {
			code, err := environment.Invite(ctx, roomID, "sam", "ai-"+strconv.Itoa(index))
			Expect(err).NotTo(HaveOccurred())

			codes = append(codes, code)
		}

		errs := integrationtest.AtOnce(21, func(index int) error {
			switch {
			case index == 10:
				return environment.RemoveMember(ctx, sam, "karo")
			case index < 10:
				_, err := joinWith(codes[index])
				return err
			default:
				_, err := environment.Invite(ctx, roomID, "sam", "web")
				return err
			}
		})

		Expect(errs[10]).To(Succeed())
		Expect(errs).To(HaveEach(SatisfyAny(Succeed(), MatchError(models.ErrBadCode), MatchError(models.ErrNoRoom))))

		expectNoAgentsAndCodes()

		lines := happened(roomID)
		Expect(lines[len(lines)-1]).To(Equal("sam left"))
	})

	Describe("the database", func() {
		It("refuses an AI without a member", func() {
			agentSession := &models.AgentSession{ID: uuid.Must(uuid.NewV7()), TokenHash: "hash"}
			agent := &models.Agent{
				ID: uuid.Must(uuid.NewV7()), RoomID: roomID, Owner: "sam", Name: "web", MemberID: uuid.Must(uuid.NewV7()), SessionID: agentSession.ID,
			}
			agent.Session.Row = agentSession

			session := environment.DB.NewSession()
			Expect(session.Add(agent)).To(Succeed())

			Expect(session.SaveChanges(ctx)).To(MatchError(linq.ErrForeignKeyViolation))
		})

		It("refuses an unused code without a member", func() {
			session := environment.DB.NewSession()
			Expect(session.Add(&models.Invite{
				ID: uuid.Must(uuid.NewV7()), CodeHash: "hash", RoomID: roomID, Owner: "sam", AgentName: "web", MemberID: uuid.Must(uuid.NewV7()),
			})).To(Succeed())

			Expect(session.SaveChanges(ctx)).To(MatchError(linq.ErrForeignKeyViolation))
		})
	})
})
