//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("deleting a room", func() {
	var (
		roomID uuid.UUID
		sam    models.RoomMember
	)

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
		sam, err = environment.Member(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())
	})

	Describe("who may", func() {
		It("is the person who manages the room", func() {
			Expect(environment.HandOver(ctx, sam, "karo")).To(Succeed())

			Expect(environment.DeleteRoom(ctx, roomID, "karo")).To(MatchError(models.ErrNotYourRoom))
			Expect(environment.DeleteRoom(ctx, roomID, "sam")).To(Succeed())
		})

		It("is no other member, and then nothing is deleted", func() {
			before := storedRows()

			Expect(environment.DeleteRoom(ctx, roomID, "sam")).To(MatchError(models.ErrNotYourRoom))
			Expect(environment.EraseDeletedRooms(ctx)).To(Succeed())

			Expect(storedRows()).To(Equal(before))
		})

		It("is nobody outside the room, who gets the same answer as for no room", func() {
			Expect(environment.DeleteRoom(ctx, roomID, "lea")).To(Equal(models.ErrNoRoom))
			Expect(environment.DeleteRoom(ctx, uuid.Must(uuid.NewV7()), "lea")).To(Equal(models.ErrNoRoom))
		})
	})

	It("also deletes a closed room", func() {
		_, err := environment.CloseRoom(ctx, roomID, "sam")
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.DeleteRoom(ctx, roomID, "karo")).To(Succeed())
		Expect(environment.Members(ctx, roomID, "karo")).Error().To(MatchError(models.ErrNoRoom))
	})

	It("makes the room answer like one that never existed, also before it is erased", func() {
		full := fillRoom("doomed")

		Expect(environment.DeleteRoom(ctx, full.roomID, "karo")).To(Succeed())

		for _, person := range []string{"karo", "sam"} {
			Expect(environment.Say(ctx, full.roomID, person, "hi")).To(Equal(models.ErrNoRoom))
			Expect(environment.DeleteRoom(ctx, full.roomID, person)).To(Equal(models.ErrNoRoom))
			Expect(environment.WaitForMessagesAs(ctx, time.Second, person, full.roomID, uuid.Nil)).Error().To(Equal(models.ErrNoRoom))
			Expect(environment.InvitePerson(ctx, full.roomID, person, "lea")).Error().To(Equal(models.ErrNoRoom))
			Expect(environment.UnreadRooms(ctx, person)).NotTo(ContainElement("doomed"))
			Expect(environment.PermissionRequests(ctx, person)).To(BeEmpty())
			Expect(environment.OpenQuestions(ctx, person)).To(BeEmpty())
			Expect(environment.PrivateNews(ctx, person)).To(BeEmpty())

			found, err := environment.SearchMessages(ctx, person, "doomed")
			Expect(err).NotTo(HaveOccurred())
			Expect(found.Messages).To(BeEmpty())
		}

		Expect(environment.FindAgent(ctx, full.agentToken)).Error().To(Equal(models.ErrNoAgent))
		Expect(environment.JoinWith(ctx, full.unusedCode)).Error().To(Equal(models.ErrBadCode))

		owned, err := environment.OwnImages(ctx, "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(owned.Images).To(BeEmpty())
		Expect(environment.ReadOwnImage(ctx, "sam", full.imageID)).Error().To(Equal(models.ErrNoImage))
		Expect(environment.DeleteOwnImage(ctx, "sam", full.imageID)).To(Equal(models.ErrNoImage))
	})

	Describe("while someone waits for news in it", func() {
		var agent models.Agent

		BeforeEach(func() { agent = rejoin(roomID) })

		// A wait that isn't woken ends with its own error after the limit.
		const limit = 5 * time.Second

		soonDeleted := func() {
			go func() {
				defer GinkgoRecover()

				time.Sleep(50 * time.Millisecond)
				Expect(environment.DeleteRoom(ctx, roomID, "karo")).To(Succeed())
			}()
		}

		It("ends the wait of a person, also in a room without AIs", func() {
			Expect(environment.Remove(ctx, agent, "karo")).To(Succeed())

			messages := thread(roomID)

			soonDeleted()

			_, err := environment.WaitForMessagesAs(ctx, limit, "sam", roomID, messages[len(messages)-1].ID)
			Expect(err).To(MatchError(models.ErrNoRoom))
		})

		It("ends the wait of an AI, which has no access anymore", func() {
			soonDeleted()

			_, err := environment.WaitForMentions(ctx, limit, agent)
			Expect(err).To(MatchError(models.ErrNoAgent))
		})

		It("ends the wait of an AI for a verdict", func() {
			requestID := askPermission(agent)

			soonDeleted()

			_, err := environment.WaitForVerdict(ctx, limit, agent, requestID)
			Expect(err).To(MatchError(models.ErrNoAgent))
		})

		It("ends the wait for a private message, for the AI and its owner", func() {
			soonDeleted()

			errs := integrationtest.AtOnce(2, func(index int) error {
				if index == 0 {
					_, err := environment.WaitForPrivateMessagesAs(ctx, limit, agent)
					return err
				}

				_, err := environment.WaitForPrivateMessages(ctx, limit, agent, "karo", uuid.Nil)

				return err
			})

			Expect(errs[0]).To(MatchError(models.ErrNoAgent))
			Expect(errs[1]).To(MatchError(models.ErrNoRoom))
		})
	})

	Describe("at the same moment", func() {
		It("has one winner when it is deleted many times", func() {
			errs := integrationtest.AtOnce(20, func(int) error { return environment.DeleteRoom(ctx, roomID, "karo") })

			Expect(errs).To(integrationtest.HaveOneWinner(models.ErrNoRoom))
		})

		It("leaves nothing of what others write, add and choose", func() {
			before := storedRows()
			full := fillRoom("doomed")

			var codes []string

			for _, name := range []string{"one", "two", "three", "four"} {
				code, err := environment.Invite(ctx, full.roomID, "sam", name)
				Expect(err).NotTo(HaveOccurred())

				codes = append(codes, code)
			}

			picture := commands.NewImage{Content: integrationtest.Picture("doomed"), Description: "doomed"}
			// Each with the only errors that a caller may get.
			tries := []struct {
				do       func(index int) error
				refusals []error
			}{
				{func(int) error { return environment.Say(ctx, full.roomID, "sam", "hi") }, []error{models.ErrNoRoom}},
				{func(int) error {
					_, err := environment.PostImages(ctx, full.roomID, "sam", "look", picture)
					return err
				}, []error{models.ErrNoRoom}},
				{func(int) error {
					_, err := environment.PostImagesAs(ctx, full.agent, "look", picture)
					return err
				}, []error{models.ErrNoAgent}},
				{func(index int) error {
					_, err := environment.JoinWith(ctx, codes[index])
					return err
				}, []error{models.ErrBadCode}},
				{func(int) error {
					_, err := environment.InvitePerson(ctx, full.roomID, "sam", "lea")
					return err
				}, []error{models.ErrNoRoom}},
				{func(int) error {
					_, err := environment.Invite(ctx, full.roomID, "karo", "cli")
					return err
				}, []error{models.ErrNoRoom}},
				{func(int) error {
					_, err := environment.SayPrivatelyAs(ctx, full.agent, "psst")
					return err
				}, []error{models.ErrNoAgent}},
				{func(int) error {
					_, err := environment.AskPermission(ctx, full.agent, askedCommand, true)
					return err
				}, []error{models.ErrNoAgent}},
				{func(int) error { return environment.SaveRoomSettings(ctx, full.roomID, "sam", true) }, []error{models.ErrNoRoom}},
				{func(int) error { return environment.DeleteOwnImage(ctx, "sam", full.imageID) }, []error{models.ErrNoImage}},
				{func(int) error { return environment.Remove(ctx, full.agent, "karo") }, []error{models.ErrNoRoom, models.ErrNoAgent}},
				{func(int) error { return environment.EraseDeletedRooms(ctx) }, nil},
			}

			const callers = 4

			errs := integrationtest.AtOnce(len(tries)*callers+1, func(index int) error {
				if index == len(tries)*callers {
					return environment.DeleteRoom(ctx, full.roomID, "karo")
				}

				return tries[index%len(tries)].do(index / len(tries))
			})

			Expect(errs[len(tries)*callers]).To(Succeed())

			for index, err := range errs[:len(tries)*callers] {
				if err != nil {
					Expect(tries[index%len(tries)].refusals).To(ContainElement(MatchError(err)), "try %d", index%len(tries))
				}
			}

			Expect(environment.EraseDeletedRooms(ctx)).To(Succeed())
			Expect(storedRows()).To(Equal(before))
			expectInNoFile("doomed")
		})

		It("lets nobody in whose code was read before", func() {
			code, err := environment.Invite(ctx, roomID, "sam", "web")
			Expect(err).NotTo(HaveOccurred())
			environment.Meanwhile(func() { Expect(environment.DeleteRoom(ctx, roomID, "karo")).To(Succeed()) })

			Expect(environment.JoinWith(ctx, code)).Error().To(MatchError(models.ErrBadCode))

			Expect(environment.DB.Source[models.Agent]().CountRows(ctx)).To(BeZero())
			Expect(environment.DB.Source[models.AgentSession]().CountRows(ctx)).To(BeZero())
		})

		It("wins against the removal of a member that read the room before", func() {
			environment.Meanwhile(func() { Expect(environment.DeleteRoom(ctx, roomID, "karo")).To(Succeed()) })

			Expect(environment.RemoveMember(ctx, sam, "karo")).To(MatchError(models.ErrNoRoom))
		})

		It("goes with the room to the person who gets it", func() {
			for range 20 {
				roomID, err := environment.Room(ctx, "login", "sam")
				Expect(err).NotTo(HaveOccurred())
				sam, err := environment.Member(ctx, roomID, "sam")
				Expect(err).NotTo(HaveOccurred())

				errs := integrationtest.AtOnce(2, func(index int) error {
					if index == 0 {
						return environment.HandOver(ctx, sam, "karo")
					}

					return environment.DeleteRoom(ctx, roomID, "karo")
				})

				if errs[0] == nil {
					Expect(errs[1]).To(MatchError(models.ErrNotYourRoom))
					Expect(managersOf(roomID)).To(Equal([]string{"sam"}))
				} else {
					Expect(errs[0]).To(MatchError(models.ErrNoRoom))
					Expect(errs[1]).NotTo(HaveOccurred())
				}
			}
		})
	})
})
