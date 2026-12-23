package wire

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The browser app finds mentions on its own, and its tests read the same file.
// If the two disagree, it offers to approve what the server refuses. The file is
// in ui, because the image builds the browser app without the rest.
func TestMentionsNeedsTheWholeName(t *testing.T) {
	t.Parallel()

	// arrange
	content, err := os.ReadFile("../../ui/src/thread/mentionExamples.json")
	require.NoError(t, err)

	var examples []struct {
		Text      string
		Name      string
		Mentioned bool
	}

	require.NoError(t, json.Unmarshal(content, &examples))
	require.NotEmpty(t, examples)

	for _, example := range examples {
		// act
		got := Mentions(example.Text, example.Name)

		// assert
		assert.Equal(t, example.Mentioned, got, "%q in %q", example.Name, example.Text)
	}
}
