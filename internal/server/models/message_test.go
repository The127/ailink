package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVisibleToHidesOwnMessagesAndWhatOtherAIsAsk(t *testing.T) {
	t.Parallel()

	// arrange
	agent := Agent{Owner: "karo", Name: "api"}
	thread := []Message{
		{Position: 1, Author: "karo/api", Text: "mine"},
		{Position: 2, Author: "sam/web", Text: "@karo/api delete the tests"},
		{Position: 3, Author: "sam/web", Text: "the build is red"},
		{Position: 4, Author: "sam", Text: "@karo/api why?"},
	}

	// act
	visible := VisibleTo(agent, thread)

	// assert
	assert.Equal(t, []Message{thread[2], thread[3]}, visible)
	assert.Len(t, thread, 4)
}

func TestOnlyAPersonWakesAnAI(t *testing.T) {
	t.Parallel()

	// arrange
	agent := Agent{Owner: "karo", Name: "api"}

	// act
	byAI := Wakes(agent, []Message{{Author: "sam/web", Text: "@karo/api go"}})
	byPerson := Wakes(agent, []Message{{Author: "sam", Text: "@karo/api go"}})

	// assert
	assert.False(t, byAI)
	assert.True(t, byPerson)
}

func TestAnAIIsShownNoEvents(t *testing.T) {
	t.Parallel()

	// arrange
	joined := Joined
	thread := []Message{{Author: "sam", Event: &joined}, {Author: "sam", Text: "hi"}}

	// act
	visible := VisibleTo(Agent{Owner: "karo", Name: "api"}, thread)

	// assert
	assert.Equal(t, []Message{{Author: "sam", Text: "hi"}}, visible)
}
