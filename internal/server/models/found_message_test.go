package models

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

func TestAnExcerptIsWhatStandsAroundTheMatch(t *testing.T) {
	t.Parallel()

	const (
		before = "a very long story about the login that nobody has to read in "
		after  = " and then the server said a lot more about it, line after line after line, until somebody turned it off and went home to sleep"
	)

	for name, test := range map[string]struct{ text, searched, want string }{
		"a short text is whole":               {"it says ERR_42 here", "ERR_42", "it says ERR_42 here"},
		"only the letters A to Z have a case": {"ÄRGER, Über über", "über", "ÄRGER, Über über"},
		"it is the first place in the text":   {"Error one, error two" + strings.Repeat(".", 200), "error", "Error one, error two" + strings.Repeat(".", 105) + "…"},
		"dots stand for what is left out": {
			"The start. " + before + "err_42" + after + " The end.", "ERR_42",
			"…" + before[len(before)-60:] + "err_42" + after[:120] + "…",
		},
		"a character is never cut": {
			strings.Repeat("ü", 61) + "err" + strings.Repeat("🙂", 121), "err",
			"…" + strings.Repeat("ü", 60) + "err" + strings.Repeat("🙂", 120) + "…",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// act
			excerpt := FoundMessage{Text: test.text}.Excerpt(test.searched)

			// assert
			assert.Equal(t, test.want, excerpt)
			assert.True(t, utf8.ValidString(excerpt))
		})
	}
}

func TestAnExcerptWithoutAMatchIsTheStartOfTheText(t *testing.T) {
	t.Parallel()

	// act
	excerpt := FoundMessage{Text: "short"}.Excerpt("much longer than the text")

	// assert
	assert.Equal(t, "short", excerpt)
}
