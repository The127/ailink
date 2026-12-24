package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNothingInAPermissionRequestIsHidden(t *testing.T) {
	t.Parallel()

	for written, want := range map[string]string{
		`{"command":"ls -la"}`:       `{"command":"ls -la"}`,
		"grün 🙂 日本":                  "grün 🙂 日本",
		"a\nb":                       "a\nb",
		"rm\u202e txt.exe":           "rm<U+202E> txt.exe",
		"ls\u200b":                   "ls<U+200B>",
		"ls\r-la\t\x1b[8m":           "ls<U+000D>-la<U+0009><U+001B>[8m",
		"a\u00a0b\u2800\u3164\ufe0f": "a<U+00A0>b<U+2800><U+3164><U+FE0F>",
		"a\u2028b":                   "a<U+2028>b",
	} {
		// act
		shown := WithHiddenShownInLines(written)

		// assert
		assert.Equal(t, want, shown)
	}
}

func TestALineBreakShowsWhereThereIsOneLine(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "Bash<U+000A>is harmless", WithHiddenShown("Bash\nis harmless"))
}

func TestAnAnswerTakesOutWhatWasAsked(t *testing.T) {
	t.Parallel()

	for allow, want := range map[bool]string{true: Allow, false: Deny} {
		// arrange
		request := PermissionRequest{Tool: "Bash", Description: "List files", Arguments: `{"command":"ls"}`, ArgumentsComplete: true}

		// act
		err := request.Answer(allow)

		// assert
		assert.NoError(t, err)
		assert.Equal(t, PermissionRequest{Verdict: want, ArgumentsComplete: true}, request)
	}
}

func TestAnAnswerStays(t *testing.T) {
	t.Parallel()

	// arrange
	request := PermissionRequest{Verdict: Deny, ArgumentsComplete: true}

	// act
	err := request.Answer(true)

	// assert
	assert.ErrorIs(t, err, ErrAnswered)
	assert.Equal(t, Deny, request.Verdict)
}

func TestWhatDoesNotShowInFullCanOnlyBeDenied(t *testing.T) {
	t.Parallel()

	// arrange
	request := PermissionRequest{Arguments: "a ⋯ 9 code points elided ⋯ b"}

	// act
	allowed := request.Answer(true)
	verdictAfterAllowing := request.Verdict
	denied := request.Answer(false)

	// assert
	assert.ErrorIs(t, allowed, ErrNotAllShown)
	assert.Empty(t, verdictAfterAllowing)
	assert.NoError(t, denied)
	assert.Equal(t, Deny, request.Verdict)
}
