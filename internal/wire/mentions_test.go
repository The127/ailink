package wire

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMentionedInFindsWholeNames(t *testing.T) {
	t.Parallel()

	// arrange
	examples := map[string][]string{
		"@karo/api why?":                 {"karo/api"},
		"ask @karo/api.":                 {"karo/api"},
		"line\n@karo/api go":             {"karo/api"},
		"@karo/api.Then stop":            {"karo/api"},
		"@karo/api-2 why?":               {"karo/api-2"},
		"@karo/api/x why?":               nil,
		"@karo/ why?":                    nil,
		"@karo why?":                     {"karo"},
		"mail@karo/api":                  nil,
		"admin@karo.gay":                 nil,
		"**@sam**":                       nil,
		"@karo.k/api why?":               {"karo.k/api"},
		"ask @karo.k/api.":               {"karo.k/api"},
		"@karo./api why?":                {"karo./api"},
		"ask @karo.k. Or @sam...":        {"karo.k", "sam"},
		"@sam @karo/api @sam @karo/web,": {"sam", "karo/api", "karo/web"},
		"nobody":                         nil,
	}

	for text, expected := range examples {
		// act
		names := MentionedIn(text)

		// assert
		assert.Equal(t, expected, names, "in %q", text)
	}
}
