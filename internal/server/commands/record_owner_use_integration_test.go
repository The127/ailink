//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"slices"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("recording that an owner uses ailink", func() {
	const day = 24 * time.Hour

	storedUse := func(name string) time.Time {
		GinkgoHelper()

		owners, err := environment.DB.Source[models.Owner]().ToList(ctx)
		Expect(err).NotTo(HaveOccurred())

		index := slices.IndexFunc(owners, func(owner models.Owner) bool { return owner.Name == name })
		Expect(index).NotTo(Equal(-1), "%s has no time", name)

		return time.Unix(owners[index].LastUsedAt, 0).UTC()
	}

	// useAt records a use by a request that read the clock at that time.
	useAt := func(name string, at time.Time) error {
		requestClock, _ := clock.NewMockClock(at)
		_, err := commands.NewRecordOwnerUseHandler(environment.DB, requestClock, integrationtest.OwnerLimit).
			Handle(ctx, commands.RecordOwnerUse{Owner: name})

		return err
	}

	// countWrites makes the database count every row of owners that is written.
	countWrites := func() func() int64 {
		GinkgoHelper()

		for _, statement := range []string{
			"CREATE TABLE owner_writes (count INTEGER)",
			"INSERT INTO owner_writes VALUES (0)",
			"CREATE TRIGGER count_owner_inserts AFTER INSERT ON owners BEGIN UPDATE owner_writes SET count = count + 1; END",
			"CREATE TRIGGER count_owner_updates AFTER UPDATE ON owners BEGIN UPDATE owner_writes SET count = count + 1; END",
		} {
			_, err := environment.DB.ExecuteSQL(ctx, statement)
			Expect(err).NotTo(HaveOccurred())
		}

		return func() int64 {
			GinkgoHelper()

			// The only statement that tells a number of rows for a number in a table.
			for count := int64(0); ; count++ {
				matching, err := environment.DB.ExecuteSQL(ctx, "UPDATE owner_writes SET count = count WHERE count = ?", count)
				Expect(err).NotTo(HaveOccurred())

				if matching == 1 {
					return count
				}
			}
		}
	}

	It("gives a new owner a time with the first request", func() {
		Expect(environment.UseBrowser(ctx, "lea")).To(Succeed())

		Expect(storedUse("lea")).To(Equal(integrationtest.Start))
	})

	It("stores the time once a day for each owner", func() {
		writes := countWrites()

		// A tab that asks every minute, until just before the next day.
		for minute := range 24 * 60 {
			Expect(useAt("karo", integrationtest.Start.Add(time.Duration(minute)*time.Minute))).To(Succeed())
		}

		Expect(writes()).To(BeEquivalentTo(1))
		Expect(storedUse("karo")).To(Equal(integrationtest.Start))

		Expect(useAt("karo", integrationtest.Start.Add(day))).To(Succeed())

		Expect(writes()).To(BeEquivalentTo(2))
		Expect(storedUse("karo")).To(Equal(integrationtest.Start.Add(day)))
	})

	It("stores the time once when many requests come at once", func() {
		writes := countWrites()

		first := integrationtest.AtOnce(20, func(int) error { return environment.UseBrowser(ctx, "karo") })

		environment.SetTime(integrationtest.Start.Add(day))

		nextDay := integrationtest.AtOnce(20, func(int) error { return environment.UseBrowser(ctx, "karo") })

		Expect(first).To(HaveEach(Succeed()))
		Expect(nextDay).To(HaveEach(Succeed()))
		Expect(writes()).To(BeEquivalentTo(2))
	})

	It("never moves the time back, also when old and new requests come at once", func() {
		const requests = 20

		// Every request is two days apart, so each of them would store its time.
		errs := integrationtest.AtOnce(requests, func(index int) error {
			return useAt("karo", integrationtest.Start.Add(time.Duration(index)*2*day))
		})
		Expect(errs).To(HaveEach(Succeed()))

		newest := integrationtest.Start.Add((requests - 1) * 2 * day)
		Expect(storedUse("karo")).To(Equal(newest))
		// The newest may have been the last by chance, so this one comes after it for sure.
		Expect(useAt("karo", integrationtest.Start)).To(Succeed())
		Expect(storedUse("karo")).To(Equal(newest))
	})

	When("the owner comes back after too long", func() {
		var (
			roomID uuid.UUID
			joined commands.JoinRoomResult
		)

		comesBack := integrationtest.Start.Add(integrationtest.OwnerLimit + day)

		BeforeEach(func() {
			var err error

			roomID, err = environment.Room(ctx, "login", "sam")
			Expect(err).NotTo(HaveOccurred())
			joined, err = environment.Join(ctx, roomID, "karo", "api")
			Expect(err).NotTo(HaveOccurred())
		})

		It("ends only the sessions of that owner's AIs", func() {
			environment.SetTime(integrationtest.Start.Add(day))
			ofSam, err := environment.Join(ctx, roomID, "sam", "web")
			Expect(err).NotTo(HaveOccurred())

			environment.SetTime(comesBack)
			Expect(environment.UseBrowser(ctx, "karo")).To(Succeed())

			_, errOfKaro := environment.FindAgent(ctx, joined.Token)
			_, errOfSam := environment.FindAgent(ctx, ofSam.Token)

			Expect(errOfKaro).To(MatchError(models.ErrOwnerAway))
			Expect(errOfSam).NotTo(HaveOccurred())
		})

		It("never lets the old token in again while many requests come at once", func() {
			environment.SetTime(comesBack)

			errs := integrationtest.AtOnce(20, func(index int) error {
				if index%2 == 0 {
					return environment.UseBrowser(ctx, "karo")
				}

				_, err := environment.FindAgent(ctx, joined.Token)

				return err
			})

			for index, err := range errs {
				if index%2 == 0 {
					Expect(err).NotTo(HaveOccurred())
				} else {
					Expect(err).To(MatchError(models.ErrOwnerAway))
				}
			}
		})

		It("doesn't end the session of an AI that was invited again meanwhile", func() {
			environment.SetTime(comesBack)

			var again commands.JoinRoomResult

			errs := integrationtest.AtOnce(20, func(index int) error {
				if index == 0 {
					var err error

					again, err = environment.Join(ctx, roomID, "karo", "api")

					return err
				}

				return environment.UseBrowser(ctx, "karo")
			})
			Expect(errs).To(HaveEach(Succeed()))

			_, errNew := environment.FindAgent(ctx, again.Token)
			_, errOld := environment.FindAgent(ctx, joined.Token)

			Expect(errNew).NotTo(HaveOccurred())
			Expect(errOld).To(MatchError(models.ErrNoAgent))
		})

		It("isn't undone by the AI marking a message as read at the same time", func() {
			question, err := environment.Post(ctx, roomID, "karo", "@karo/api why?")
			Expect(err).NotTo(HaveOccurred())
			environment.SetTime(comesBack)
			environment.Meanwhile(func() {
				Expect(environment.UseBrowser(ctx, "karo")).To(Succeed())
			})

			Expect(environment.MarkRead(ctx, joined.Agent, question.ID)).To(Succeed())

			_, err = environment.FindAgent(ctx, joined.Token)
			Expect(err).To(MatchError(models.ErrOwnerAway))
		})
	})
})
