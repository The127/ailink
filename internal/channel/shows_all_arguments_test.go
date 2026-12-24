package channel

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestArgumentsCountAsShortenedWheneverThatIsPossible(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("a", 3000)

	for _, test := range []struct {
		name, preview, version string
		want                   bool
	}{
		{"short", "ls", "2.1.358", true},
		{"long, but not marked", long, "2.1.211", true},
		{"marked", "a ⋯ 1200 code points elided ⋯ b", "2.1.358", false},
		{"with a mark that has other words", "a ⋯ b", "2.1.358", false},
		{"with a value that Claude Code can't show", `{ "edits": (value unserializable) }`, "2.1.358", false},
		{"nothing at all", "", "2.1.358", false},
		{"cut by an old version", strings.Repeat("a", 199) + "…", "2.1.210", false},
		{"cut by an old version in the middle of a pair", strings.Repeat("a", 150) + "…", "2.1.210", false},
		{"as long as an old version sends", strings.Repeat("a", 200), "2.1.210", false},
		{"with characters that count twice", strings.Repeat("🙂", 100), "2.1.210", false},
		{"short from an old version", strings.Repeat("a", 199), "2.1.210", true},
		{"long from a test version before the marks", long, "2.1.211-beta.1", false},
		{"long from a version that can't be read", long, "latest", false},
		{"long without a version", long, "", false},
	} {
		// act
		got := showsAllArguments(test.preview, test.version)

		// assert
		assert.Equal(t, test.want, got, test.name)
	}
}
