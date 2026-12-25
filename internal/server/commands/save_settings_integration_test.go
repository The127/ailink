//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("saving the settings for every room", func() {
	It("keeps the last choice, and changes nobody else's", func() {
		Expect(environment.SaveSettings(ctx, "karo", true)).To(Succeed())
		Expect(environment.SaveSettings(ctx, "sam", true)).To(Succeed())
		Expect(environment.SaveSettings(ctx, "karo", false)).To(Succeed())

		Expect(environment.Settings(ctx, "karo")).To(BeFalse())
		Expect(environment.Settings(ctx, "sam")).To(BeTrue())
	})

	It("keeps one choice for each person when many save at once", func() {
		owners := []string{"karo", "sam"}

		errs := integrationtest.AtOnce(20, func(index int) error {
			// karo always chooses the one and sam the other, so a mix-up shows.
			return environment.SaveSettings(ctx, owners[index%2], index%2 == 0)
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(environment.DB.Source[models.OwnerSettings]().CountRows(ctx)).To(BeEquivalentTo(2))
		Expect(environment.Settings(ctx, "karo")).To(BeTrue())
		Expect(environment.Settings(ctx, "sam")).To(BeFalse())
	})

	It("changes several settings at once, and leaves alone what isn't named", func() {
		Expect(environment.HideAutoModeWarning(ctx, "karo", true)).To(Succeed())

		Expect(environment.ChangeSettings(ctx, commands.SaveSettings{Owner: "karo", AnswersEveryone: new(true), OwnAgentsTalkLimit: new(3)})).To(Succeed())

		Expect(environment.Settings(ctx, "karo")).To(BeTrue())
		Expect(environment.OwnAgentsTalkLimit(ctx, "karo")).To(Equal(3))
		Expect(environment.AutoModeWarningHidden(ctx, "karo")).To(BeTrue())
		Expect(environment.OwnAgentsTalk(ctx, "karo")).To(BeFalse())
	})

	It("stores none of them when the database refuses one", func() {
		Expect(environment.ChangeSettings(ctx, commands.SaveSettings{Owner: "karo", AnswersEveryone: new(true), OwnAgentsTalkLimit: new(101)})).
			To(MatchError(models.ErrBadOwnAgentsTalkLimit))

		Expect(environment.Settings(ctx, "karo")).To(BeFalse())
	})

	It("is refused when it names no setting", func() {
		Expect(environment.ChangeSettings(ctx, commands.SaveSettings{Owner: "karo"})).To(MatchError(models.ErrNoSettingToChange))
	})
})

var _ = Describe("hiding the warning about auto mode", func() {
	It("keeps the last choice, and changes nobody else's", func() {
		Expect(environment.HideAutoModeWarning(ctx, "karo", true)).To(Succeed())
		Expect(environment.HideAutoModeWarning(ctx, "sam", true)).To(Succeed())
		Expect(environment.HideAutoModeWarning(ctx, "karo", false)).To(Succeed())

		Expect(environment.AutoModeWarningHidden(ctx, "karo")).To(BeFalse())
		Expect(environment.AutoModeWarningHidden(ctx, "sam")).To(BeTrue())
	})

	It("leaves alone who can ask the AIs, and the other way round", func() {
		Expect(environment.SaveSettings(ctx, "karo", true)).To(Succeed())
		Expect(environment.HideAutoModeWarning(ctx, "karo", true)).To(Succeed())
		Expect(environment.Settings(ctx, "karo")).To(BeTrue())

		Expect(environment.SaveSettings(ctx, "karo", false)).To(Succeed())
		Expect(environment.AutoModeWarningHidden(ctx, "karo")).To(BeTrue())
	})

	It("loses neither choice when two tabs save the two settings at once", func() {
		owners := []string{"karo", "sam", "lea", "kim", "alex"}

		// Nobody has settings yet, so the two saves of a person also race to add them.
		errs := integrationtest.AtOnce(2*len(owners), func(index int) error {
			owner := owners[index/2]
			if index%2 == 0 {
				return environment.SaveSettings(ctx, owner, true)
			}

			return environment.HideAutoModeWarning(ctx, owner, true)
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(environment.DB.Source[models.OwnerSettings]().CountRows(ctx)).To(BeEquivalentTo(len(owners)))

		for _, owner := range owners {
			Expect(environment.Settings(ctx, owner)).To(BeTrue(), owner)
			Expect(environment.AutoModeWarningHidden(ctx, owner)).To(BeTrue(), owner)
		}
	})
})

var _ = Describe("letting the own AIs talk to each other", func() {
	It("is off at first, keeps the last choice, and changes nobody else's", func() {
		Expect(environment.OwnAgentsTalk(ctx, "karo")).To(BeFalse())

		Expect(environment.LetOwnAgentsTalk(ctx, "karo", true)).To(Succeed())
		Expect(environment.LetOwnAgentsTalk(ctx, "sam", true)).To(Succeed())
		Expect(environment.LetOwnAgentsTalk(ctx, "karo", false)).To(Succeed())

		Expect(environment.OwnAgentsTalk(ctx, "karo")).To(BeFalse())
		Expect(environment.OwnAgentsTalk(ctx, "sam")).To(BeTrue())
	})

	It("loses no choice when three tabs save the three settings at once", func() {
		owners := []string{"karo", "sam", "lea", "kim", "alex"}

		// Nobody has settings yet, so the saves of a person also race to add them.
		errs := integrationtest.AtOnce(3*len(owners), func(index int) error {
			owner := owners[index/3]

			switch index % 3 {
			case 0:
				return environment.SaveSettings(ctx, owner, true)
			case 1:
				return environment.HideAutoModeWarning(ctx, owner, true)
			default:
				return environment.LetOwnAgentsTalk(ctx, owner, true)
			}
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(environment.DB.Source[models.OwnerSettings]().CountRows(ctx)).To(BeEquivalentTo(len(owners)))

		for _, owner := range owners {
			Expect(environment.Settings(ctx, owner)).To(BeTrue(), owner)
			Expect(environment.AutoModeWarningHidden(ctx, owner)).To(BeTrue(), owner)
			Expect(environment.OwnAgentsTalk(ctx, owner)).To(BeTrue(), owner)
		}
	})
})

var _ = Describe("choosing how many messages the own AIs can send each other", func() {
	It("is 10 at first, keeps the last choice, and changes nobody else's", func() {
		Expect(environment.OwnAgentsTalkLimit(ctx, "karo")).To(Equal(10))

		Expect(environment.LimitOwnAgentsTalk(ctx, "karo", 20)).To(Succeed())
		Expect(environment.LimitOwnAgentsTalk(ctx, "sam", 5)).To(Succeed())
		Expect(environment.LimitOwnAgentsTalk(ctx, "karo", 30)).To(Succeed())

		Expect(environment.OwnAgentsTalkLimit(ctx, "karo")).To(Equal(30))
		Expect(environment.OwnAgentsTalkLimit(ctx, "sam")).To(Equal(5))
	})

	It("takes the smallest and the largest number, and the database refuses what is outside", func() {
		// The first refusal is for a new row, the later ones are for a stored one.
		Expect(environment.LimitOwnAgentsTalk(ctx, "karo", 0)).To(MatchError(models.ErrBadOwnAgentsTalkLimit))
		Expect(environment.DB.Source[models.OwnerSettings]().CountRows(ctx)).To(BeZero())

		Expect(environment.LimitOwnAgentsTalk(ctx, "karo", 1)).To(Succeed())
		Expect(environment.LimitOwnAgentsTalk(ctx, "karo", 0)).To(MatchError(models.ErrBadOwnAgentsTalkLimit))
		Expect(environment.LimitOwnAgentsTalk(ctx, "karo", -1)).To(MatchError(models.ErrBadOwnAgentsTalkLimit))
		Expect(environment.OwnAgentsTalkLimit(ctx, "karo")).To(Equal(1))

		Expect(environment.LimitOwnAgentsTalk(ctx, "karo", 100)).To(Succeed())
		Expect(environment.LimitOwnAgentsTalk(ctx, "karo", 101)).To(MatchError(models.ErrBadOwnAgentsTalkLimit))
		Expect(environment.OwnAgentsTalkLimit(ctx, "karo")).To(Equal(100))
	})

	DescribeTable("leaves another setting alone, and the other way round",
		func(saveOther func() error, readOther func() (bool, error)) {
			Expect(saveOther()).To(Succeed())
			Expect(environment.OwnAgentsTalkLimit(ctx, "karo")).To(Equal(10), "for someone who chose only the other one")

			Expect(environment.LimitOwnAgentsTalk(ctx, "karo", 20)).To(Succeed())
			Expect(readOther()).To(BeTrue())

			Expect(saveOther()).To(Succeed())
			Expect(environment.OwnAgentsTalkLimit(ctx, "karo")).To(Equal(20))
		},
		Entry("who can ask the AIs",
			func() error { return environment.SaveSettings(ctx, "karo", true) },
			func() (bool, error) { return environment.Settings(ctx, "karo") }),
		Entry("the warning about auto mode",
			func() error { return environment.HideAutoModeWarning(ctx, "karo", true) },
			func() (bool, error) { return environment.AutoModeWarningHidden(ctx, "karo") }),
		Entry("whether the own AIs talk to each other",
			func() error { return environment.LetOwnAgentsTalk(ctx, "karo", true) },
			func() (bool, error) { return environment.OwnAgentsTalk(ctx, "karo") }),
	)

	It("loses no choice when four tabs save the four settings at once", func() {
		owners := []string{"karo", "sam", "lea", "kim", "alex"}

		// Nobody has settings yet, so the saves of a person also race to add them.
		errs := integrationtest.AtOnce(4*len(owners), func(index int) error {
			owner := owners[index/4]

			switch index % 4 {
			case 0:
				return environment.SaveSettings(ctx, owner, true)
			case 1:
				return environment.HideAutoModeWarning(ctx, owner, true)
			case 2:
				return environment.LetOwnAgentsTalk(ctx, owner, true)
			default:
				return environment.LimitOwnAgentsTalk(ctx, owner, 20)
			}
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(environment.DB.Source[models.OwnerSettings]().CountRows(ctx)).To(BeEquivalentTo(len(owners)))

		for _, owner := range owners {
			Expect(environment.Settings(ctx, owner)).To(BeTrue(), owner)
			Expect(environment.AutoModeWarningHidden(ctx, owner)).To(BeTrue(), owner)
			Expect(environment.OwnAgentsTalk(ctx, owner)).To(BeTrue(), owner)
			Expect(environment.OwnAgentsTalkLimit(ctx, owner)).To(Equal(20), owner)
		}
	})
})
