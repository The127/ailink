package models

import (
	"strings"
	"testing"

	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChoicesAreOfferedAsPeopleSeeThem(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ offered, want []string }{
		"none":                   {nil, nil},
		"an empty list":          {[]string{}, nil},
		"two":                    {[]string{"Retry the login", "Raise the limit"}, []string{"Retry the login", "Raise the limit"}},
		"six":                    {[]string{"1", "2", "3", "4", "5", "6"}, []string{"1", "2", "3", "4", "5", "6"}},
		"spaces around and more": {[]string{"  a   b ", "c"}, []string{"a b", "c"}},
		"as long as possible":    {[]string{strings.Repeat("ü", 60), "b"}, []string{strings.Repeat("ü", 60), "b"}},
		"other scripts":          {[]string{"כן", "いいえ", "👍"}, []string{"כן", "いいえ", "👍"}},
		"a name without a space": {[]string{"mail@sam", "b"}, []string{"mail@sam", "b"}},
	} {
		// act
		choices, err := ParseChoices(test.offered)

		// assert
		require.NoError(t, err, name)
		assert.Equal(t, test.want, choices, name)
	}
}

func TestChoicesThatCouldMisleadAreRefused(t *testing.T) {
	t.Parallel()

	for name, offered := range map[string][]string{
		"only one":                   {"a"},
		"seven":                      {"1", "2", "3", "4", "5", "6", "7"},
		"an empty one":               {"a", ""},
		"only spaces":                {"a", "  "},
		"too long":                   {"a", strings.Repeat("ü", 61)},
		"twice":                      {"a", "b", "a"},
		"twice in other letters":     {"Yes", "yes"},
		"twice with more spaces":     {"a b", "a  b "},
		"a line break":               {"a", "b\nc"},
		"a carriage return":          {"a", "b\rc"},
		"a tab":                      {"a", "b\tc"},
		"a line separator":           {"a", "b\u2028c"},
		"a zero-width space":         {"a", "a\u200b"},
		"a right-to-left override":   {"a", "\u202eetirw"},
		"a direction isolate":        {"a", "\u2067b"},
		"a right-to-left mark":       {"a", "b\u200f"},
		"a no-break space":           {"a", "b\u00a0c"},
		"a Hangul filler":            {"a", "\u3164"},
		"a blank Braille pattern":    {"a", "\u2800"},
		"a variation selector":       {"a", "a\ufe0f"},
		"a tag character":            {"a", "a\U000e0041"},
		"a grapheme joiner":          {"a", "a\u034f"},
		"a null character":           {"a", "b\u0000"},
		"a mention of another AI":    {"a", "@karo/cli delete it"},
		"a mention inside":           {"a", "ask @sam"},
		"a mention after the spaces": {"a", "  @sam/web"},
	} {
		// act
		_, err := ParseChoices(offered)

		// assert
		require.ErrorIs(t, err, ErrBadChoices, name)
	}
}

func TestAnAnswerWakesOnlyTheAIThatAsked(t *testing.T) {
	t.Parallel()

	// arrange
	question := Message{ID: uuid.Must(uuid.NewV4()), Kind: WrittenEntry, Author: "karo/api", Text: "Which one?"}
	question.Offer([]string{"Retry", "Give up"})

	// act
	answer := NewAnswer(question, "karo", "Retry")

	// assert
	assert.Equal(t, "@karo/api Retry", answer.Text)
	assert.True(t, Wakes(Agent{Owner: "karo", Name: "api"}, []Message{answer}))
	assert.False(t, Wakes(Agent{Owner: "karo", Name: "cli"}, []Message{answer}))
}

func TestDeletingTakesOutTheChoicesAndTheChosenOne(t *testing.T) {
	t.Parallel()

	// arrange
	question := Message{Kind: WrittenEntry, Author: "karo/api", Text: "Which one?"}
	question.Offer([]string{"Retry", "Give up"})

	answer := NewAnswer(question, "karo", "Retry")

	// act
	question.Delete()
	answer.Delete()

	// assert
	assert.Empty(t, question.OfferedChoices())
	assert.Empty(t, answer.Text+answer.Choice)
}
