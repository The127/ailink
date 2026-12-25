//go:build unix

package api

import (
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// It isn't parallel, because the processor time is that of the whole process. Go runs
// the parallel tests of the package only after the others. A clock would also count how
// long a text waits for other programs, and a long text waits more often.
func TestTheWorkForATextGrowsWithItsLength(t *testing.T) {
	const (
		longLength  = 32_768
		timesLonger = 8
		// Below this, a run of the garbage collector would count too much.
		leastTime = 50 * time.Millisecond
	)

	for _, repeated := range []string{"[a](", "- ", "*a_ ", "a*b_", "<!--\n" + fence + "\n-->\n", "`a``", "|a|b|\n|-|-|\n"} {
		// arrange
		long := strings.Repeat(repeated, longLength/len(repeated)) + "<b>"
		short := strings.Repeat(repeated, longLength/timesLonger/len(repeated)) + "<b>"

		var longTime, shortTime time.Duration

		// act: both read the same number of characters
		for shortTime < leastTime {
			start := processorTime(t)

			asQuote(long)

			between := processorTime(t)

			for range timesLonger {
				asQuote(short)
			}

			longTime += between - start
			shortTime += processorTime(t) - between
		}

		// assert: if the work grew with the square of the length, it would be 8 times as much
		assert.Less(t, longTime.Seconds()/shortTime.Seconds(), 3.0, repeated)
	}
}

func processorTime(t *testing.T) time.Duration {
	t.Helper()

	var usage syscall.Rusage

	require.NoError(t, syscall.Getrusage(syscall.RUSAGE_SELF, &usage))

	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
}
