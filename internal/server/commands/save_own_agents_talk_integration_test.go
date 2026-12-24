//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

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
