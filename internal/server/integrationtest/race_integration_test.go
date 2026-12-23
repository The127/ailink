//go:build integration

package integrationtest_test

import (
	"ailink/internal/server/integrationtest"
	"errors"
	"strconv"
	"sync/atomic"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestIntegrationtest(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "integrationtest")
}

var _ = Describe("racing", func() {
	var (
		errRefused = errors.New("refused")
		errOther   = errors.New("something else")
	)

	It("returns the error of each try in its place", func() {
		errs := integrationtest.AtOnce(3, func(index int) error {
			if index == 1 {
				return errRefused
			}

			return nil
		})

		Expect(errs).To(Equal([]error{nil, errRefused, nil}))
	})

	DescribeTable("has one winner",
		func(errs []error, matches bool) {
			Expect(integrationtest.HaveOneWinner(errRefused).Match(errs)).To(Equal(matches))
		},
		Entry("when one succeeds and the others are refused", []error{errRefused, nil, errRefused}, true),
		Entry("but not when two succeed", []error{nil, nil, errRefused}, false),
		Entry("but not when all are refused", []error{errRefused, errRefused}, false),
		Entry("but not when one fails with another error", []error{nil, errOther}, false),
	)

	It("does something once in between, also when many save at once", func(ctx SpecContext) {
		environment := integrationtest.NewForSpec(ctx)

		var times atomic.Int32

		environment.Meanwhile(func() {
			times.Add(1)

			_, err := environment.Room(ctx, "in between")
			Expect(err).NotTo(HaveOccurred())
		})

		errs := integrationtest.AtOnce(10, func(index int) error {
			_, err := environment.Room(ctx, strconv.Itoa(index))
			return err
		})

		Expect(errs).To(HaveEach(Succeed()))
		Expect(times.Load()).To(BeEquivalentTo(1))
	})
})
