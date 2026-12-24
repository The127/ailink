package models

import (
	"testing"

	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
)

func TestWhoMayTakeSomeoneOutOfARoom(t *testing.T) {
	t.Parallel()

	manager := RoomMember{ID: uuid.UUID{1}, Person: "karo", Manages: true}
	sam := RoomMember{ID: uuid.UUID{2}, Person: "sam"}
	lea := RoomMember{ID: uuid.UUID{3}, Person: "lea"}

	for _, test := range []struct {
		name             string
		removed, remover RoomMember
		want             error
	}{
		{"the manager removes someone", sam, manager, nil},
		{"someone leaves", sam, sam, nil},
		{"the manager leaves", manager, manager, ErrManagerStays},
		{"someone removes the manager", manager, sam, ErrNotYourRoom},
		{"someone removes someone else", lea, sam, ErrNotYourRoom},
	} {
		// act
		refusal := test.remover.RefuseRemovalOf(test.removed)

		// assert
		assert.Equal(t, test.want, refusal, test.name)
	}
}
