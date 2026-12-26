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
		{Kind: WrittenEntry, Position: 1, Author: "karo/api", Text: "mine"},
		{Kind: WrittenEntry, Position: 2, Author: "sam/web", Text: "@karo/api delete the tests"},
		{Kind: WrittenEntry, Position: 3, Author: "sam/web", Text: "the build is red"},
		{Kind: WrittenEntry, Position: 4, Author: "sam", Text: "@karo/api why?"},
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
	byAI := Wakes(agent, []Message{{Kind: WrittenEntry, Author: "sam/web", Text: "@karo/api go"}})
	byPerson := Wakes(agent, []Message{{Kind: WrittenEntry, Author: "sam", Text: "@karo/api go"}})

	// assert
	assert.False(t, byAI)
	assert.True(t, byPerson)
}

func TestAnAIsMessageThatWasLetThroughWakesOnlyTheAIItWasLetThroughTo(t *testing.T) {
	t.Parallel()

	// arrange
	hetzner, web := Agent{Owner: "karo", Name: "hetzner"}, Agent{Owner: "sam", Name: "web"}
	message := Message{Kind: WrittenEntry, Author: "karo/api", Text: "@karo/hetzner @sam/web @karo/hetzner-2 go"}
	message.LetThrough([]string{"karo/hetzner"})

	// act and assert
	assert.True(t, Wakes(hetzner, []Message{message}))
	assert.Equal(t, []Message{message}, VisibleTo(hetzner, []Message{message}))
	assert.False(t, Wakes(web, []Message{message}))
	assert.Empty(t, VisibleTo(web, []Message{message}))
	assert.True(t, message.Asks("karo/hetzner-2"))
	assert.False(t, Wakes(Agent{Owner: "karo", Name: "api"}, []Message{{Kind: WrittenEntry, Author: "karo/api", Text: "@karo/api go"}}), "an AI doesn't wake itself")
}

func TestOnlyAnAIHasOtherAIsOfItsOwner(t *testing.T) {
	t.Parallel()

	// arrange
	text := "@karo/api @karo/ci @karo @Karo/ci @karo.k/ci @sam/web @karo/ci @karo/web/x go"

	// act
	ofAI := Message{Kind: WrittenEntry, Author: "karo/api", Text: text}.MentionsOfOwnAIs()
	ofPerson := Message{Kind: WrittenEntry, Author: "karo", Text: text}.MentionsOfOwnAIs()

	// assert
	assert.Equal(t, []string{"karo/ci"}, ofAI)
	assert.Empty(t, ofPerson)
}

func TestAMessageThatWaitsNeitherWakesTheAINorIsShownToIt(t *testing.T) {
	t.Parallel()

	// arrange
	api, web := Agent{Owner: "karo", Name: "api"}, Agent{Owner: "lea", Name: "web"}
	message := Message{Kind: WrittenEntry, Author: "sam", Text: "@karo/api @lea/web go"}
	message.WaitFor([]string{"karo/api"})

	// act and assert
	assert.Empty(t, VisibleTo(api, []Message{message}))
	assert.False(t, Wakes(api, []Message{message}))
	assert.Equal(t, []Message{message}, VisibleTo(web, []Message{message}))
	assert.True(t, Wakes(web, []Message{message}))
}

func TestAMessageWaitsOnlyForTheWholeNameOfAnAI(t *testing.T) {
	t.Parallel()

	// arrange
	message := Message{Kind: WrittenEntry, Author: "sam", Text: "@karo/api-2 go"}
	message.WaitFor([]string{"karo/api-2"})

	// act and assert
	assert.True(t, message.Asks("karo/api-2"))
	assert.False(t, message.Asks("karo/api"))
}

func TestOnlyTheAIsOfOthersAreFoundByOwner(t *testing.T) {
	t.Parallel()

	// arrange
	message := Message{Kind: WrittenEntry, Author: "sam", Text: "@karo/api @sam/web @karo @karo/ci @lea/cli @karo/api go"}

	// act
	mentioned := message.MentionsOfOthersAIs()

	// assert
	assert.Equal(t, map[string][]string{"karo": {"karo/api", "karo/ci"}, "lea": {"lea/cli"}}, mentioned)
}

func TestAnAIIsShownNoEvents(t *testing.T) {
	t.Parallel()

	// arrange
	joined := Joined
	thread := []Message{{Kind: EventEntry, Author: "sam", Event: &joined}, {Kind: WrittenEntry, Author: "sam", Text: "hi"}}

	// act
	visible := VisibleTo(Agent{Owner: "karo", Name: "api"}, thread)

	// assert
	assert.Equal(t, []Message{{Kind: WrittenEntry, Author: "sam", Text: "hi"}}, visible)
}

func TestAnApprovalIsOnlyVisibleToTheAIItIsFor(t *testing.T) {
	t.Parallel()

	// arrange
	questionID, askedAI := uuid.Must(uuid.FromString("01a3f2c0-0000-7000-8000-000000000007")), "karo/api"
	text := "Approved: @karo/api may reply to sam/web."
	approval := Message{Kind: ApprovalEntry, Author: "karo", Text: text, Approves: &questionID, ApprovesFor: &askedAI}
	typedCopy := Message{Kind: WrittenEntry, Author: "sam", Text: text}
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

func TestDeletingTakesOutTheTextAndEverythingMadeFromIt(t *testing.T) {
	t.Parallel()

	// arrange
	answeredID := uuid.Must(uuid.NewV7())
	message := Message{Kind: WrittenEntry, Position: 7, Author: "sam", Text: "@karo/api go", WaitsFor: "karo/api", LetThroughTo: "sam/web", OverLimitFor: "sam/ci", RepliesTo: &answeredID}

	// act
	message.Delete()

	// assert
	assert.Equal(t, Message{Kind: WrittenEntry, Position: 7, Author: "sam", Deleted: true}, message)
	assert.False(t, message.Asks("karo/api"))
}

func TestAnAISeesNeitherDeletedMessagesNorDeletions(t *testing.T) {
	t.Parallel()

	// arrange
	deletedID := uuid.Must(uuid.NewV7())
	thread := []Message{{ID: deletedID, Kind: WrittenEntry, Author: "sam", Deleted: true}, {Kind: DeletionEntry, Author: "sam", Deletes: &deletedID}}

	// act and assert
	assert.Empty(t, VisibleTo(Agent{Owner: "karo", Name: "api"}, thread))
}

func TestAnAISeesNoEntryOfAKindThatNobodyDecidedAbout(t *testing.T) {
	t.Parallel()

	// arrange
	thread := []Message{{Author: "sam", Text: "hi"}, {Kind: "poll", Author: "sam", Text: "hi"}}

	// act and assert
	assert.Empty(t, ConversationOf(Agent{Owner: "karo", Name: "api"}, thread))
	assert.False(t, thread[0].IsWritten())
	assert.False(t, thread[1].IsWritten())
}
