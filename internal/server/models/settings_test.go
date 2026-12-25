package models_test

import (
	"ailink/internal/server/models"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAChoiceForTheRoomWinsOverTheGeneralOne(t *testing.T) {
	t.Parallel()

	yes, no := new(true), new(false)

	for _, test := range []struct {
		general models.OwnerSettings
		inRoom  models.OwnerRoomSettings
		want    models.OwnerSettings
	}{
		{models.OwnerSettings{}, models.OwnerRoomSettings{}, models.OwnerSettings{}},
		{models.OwnerSettings{}, models.OwnerRoomSettings{AnswersEveryone: yes}, models.OwnerSettings{AnswersEveryone: true}},
		{models.OwnerSettings{}, models.OwnerRoomSettings{OwnAgentsTalk: yes}, models.OwnerSettings{OwnAgentsTalk: true}},
		{
			models.OwnerSettings{AnswersEveryone: true, OwnAgentsTalk: true, AutoModeWarningHidden: true, OwnAgentsTalkLimit: 20},
			models.OwnerRoomSettings{},
			models.OwnerSettings{AnswersEveryone: true, OwnAgentsTalk: true, AutoModeWarningHidden: true, OwnAgentsTalkLimit: 20},
		},
		{models.OwnerSettings{AnswersEveryone: true, OwnAgentsTalk: true}, models.OwnerRoomSettings{AnswersEveryone: no}, models.OwnerSettings{OwnAgentsTalk: true}},
		{models.OwnerSettings{AnswersEveryone: true, OwnAgentsTalk: true}, models.OwnerRoomSettings{OwnAgentsTalk: no}, models.OwnerSettings{AnswersEveryone: true}},
	} {
		// act
		counting := test.general.InRoom(test.inRoom)

		// assert
		assert.Equal(t, test.want, counting)
	}
}
