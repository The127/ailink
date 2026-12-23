package wire

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMentionsNeedsTheWholeName(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]bool{
		"@karo/api why?":     true,
		"ask @karo/api.":     true,
		"@karo/api-2 why?":   false,
		"@karo why?":         false,
		"mail@karo/api":      false,
		"@karo/api/x why?":   false,
		"line\n@karo/api go": true,
	} {
		// act
		got := Mentions(text, "karo/api")

		// assert
		assert.Equal(t, want, got, "%q", text)
	}
}
