//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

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
