package models

import (
	"testing"

	"github.com/gofrs/uuid/v5"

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

func TestAnApprovalIsOnlyVisibleToTheAIItIsFor(t *testing.T) {
	t.Parallel()

	// arrange
	questionID, askedAI := uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000007")), "karo/api"
	text := "Approved: @karo/api may reply to sam/web."
	approval := Message{Author: "karo", Text: text, Approves: &questionID, ApprovesFor: &askedAI}
	typedCopy := Message{Author: "sam", Text: text}
	thread := []Message{approval, typedCopy}

	// act
	visibleToAsked := VisibleTo(Agent{Owner: "karo", Name: "api"}, thread)
	visibleToAsking := VisibleTo(Agent{Owner: "sam", Name: "web"}, thread)
	visibleToOwnersOther := VisibleTo(Agent{Owner: "karo", Name: "cli"}, thread)

	// assert
	assert.Equal(t, []Message{approval, typedCopy}, visibleToAsked)
	assert.Equal(t, []Message{typedCopy}, visibleToAsking)
	assert.Equal(t, []Message{typedCopy}, visibleToOwnersOther)
}
