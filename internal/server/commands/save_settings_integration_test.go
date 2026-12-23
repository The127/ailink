//go:build integration

package commands_test

import (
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
})
