//go:build integration

package queries_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("reading the settings for every room", func() {
	It("says that someone who never chose is asked first", func() {
		Expect(environment.Settings(ctx, "karo")).To(BeFalse())
	})

	It("returns what the person chose, and not what someone else did", func() {
		Expect(environment.SaveSettings(ctx, "karo", true)).To(Succeed())

		Expect(environment.Settings(ctx, "karo")).To(BeTrue())
		Expect(environment.Settings(ctx, "Karo")).To(BeFalse())
		Expect(environment.Settings(ctx, "sam")).To(BeFalse())
	})
})
