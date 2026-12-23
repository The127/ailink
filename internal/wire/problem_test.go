package wire

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAProblemIsOneLineWithEveryMistake(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		problem Problem
		want    string
	}{
		{Problem{}, ""},
		{Problem{Detail: "there is no such room"}, "there is no such room"},
		{
			Problem{Detail: "validation failed", Errors: []Mistake{{Message: "too long", Location: "body.name"}, {Message: "odd"}}},
			"validation failed: body.name: too long, odd",
		},
	} {
		// act
		text := test.problem.Text()

		// assert
		assert.Equal(t, test.want, text)
	}
}
