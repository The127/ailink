package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWhoMayTakeSomeoneOutOfARoom(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name            string
		person, remover string
		want            error
	}{
		{"the opener removes someone", "sam", "karo", nil},
		{"someone leaves", "sam", "sam", nil},
		{"the opener leaves", "karo", "karo", ErrOpenerStays},
		{"someone removes the opener", "karo", "sam", ErrNotYourRoom},
		{"someone removes someone else", "lea", "sam", ErrNotYourRoom},
		{"the letters differ in case", "Karo", "karo", nil},
	} {
		// arrange
		room := Room{OpenedBy: "karo"}

		// act
		refusal := room.RefuseRemoval(test.person, test.remover)

		// assert
		assert.Equal(t, test.want, refusal, test.name)
	}
}
