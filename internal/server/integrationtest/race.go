//go:build integration

package integrationtest

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/The127/golinq/linq"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
)

// AtOnce calls try count times at once, each with its own index from 0, and
// waits for all of them. It returns their errors by index, so that the spec
// checks them on its own goroutine.
func AtOnce(count int, try func(index int) error) []error {
	errs := slices.Repeat([]error{nil}, count)

	var tries sync.WaitGroup
	for index := range count {
		tries.Go(func() {
			// A failed Expect panics, and on this goroutine that would end the
			// whole test run instead of the spec.
			defer GinkgoRecover()

			errs[index] = try(index)
		})
	}

	tries.Wait()

	return errs
}

// HaveOneWinner matches the errors of AtOnce if exactly one try succeeded and
// every other one got the refusal.
func HaveOneWinner(refusal error) types.GomegaMatcher {
	countWinners := func(errs []error) int {
		winners := 0

		for _, err := range errs {
			if err == nil {
				winners++
			}
		}

		return winners
	}

	return SatisfyAll(
		HaveEach(SatisfyAny(Succeed(), MatchError(refusal))),
		WithTransform(countWinners, Equal(1)),
	)
}

// Meanwhile runs something once, after the next save has read its rows and
// before it writes them. That is the worst moment for another caller to get in,
// and AtOnce only hits it by chance. A spec that uses it proves that the save
// notices that its rows are out of date. The spec fails if there was no save,
// because then it proved nothing.
//
// It suits commands that save a session on its own, like JoinRoom, RemoveAgent
// and RemoveMember. PostMessage, PostAsAgent and ApproveQuestion save inside a
// transaction, which holds the only connection, so something would wait for it for
// ever.
//
// golinq can't take the hook out again, so it stays until the environment ends.
func (environment *Environment) Meanwhile(something func()) {
	// Not a sync.Once: something saves too, which calls the hook again, and it
	// would wait for itself.
	var started atomic.Bool

	environment.DB.OnSaving(func(context.Context, *linq.SaveContext) error {
		if started.CompareAndSwap(false, true) {
			something()
		}

		return nil
	})

	DeferCleanup(func() {
		Expect(started.Load()).To(BeTrue(), "nothing was saved, so nothing happened meanwhile")
	})
}
