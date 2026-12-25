package queries

import (
	"context"
	"sync"
)

// personTurns lets each person do one thing at a time. It is ready to use.
type personTurns struct {
	mutex    sync.Mutex
	byPerson map[string]*personTurn
}

type personTurn struct {
	// taken holds one item while someone has the turn.
	taken chan struct{}
	// users counts who has the turn or waits for it. Without any it is forgotten.
	users int
}

// wait returns once it is the person's turn. Call finish when done.
func (turns *personTurns) wait(ctx context.Context, person string) (finish func(), err error) {
	turn := turns.join(person)

	select {
	case turn.taken <- struct{}{}:
		return func() {
			<-turn.taken
			turns.leave(person)
		}, nil
	case <-ctx.Done():
		turns.leave(person)

		return nil, ctx.Err()
	}
}

func (turns *personTurns) join(person string) *personTurn {
	turns.mutex.Lock()
	defer turns.mutex.Unlock()

	turn, exists := turns.byPerson[person]
	if !exists {
		if turns.byPerson == nil {
			turns.byPerson = map[string]*personTurn{}
		}

		turn = &personTurn{taken: make(chan struct{}, 1)}
		turns.byPerson[person] = turn
	}

	turn.users++

	return turn
}

func (turns *personTurns) leave(person string) {
	turns.mutex.Lock()
	defer turns.mutex.Unlock()

	turn := turns.byPerson[person]

	turn.users--
	if turn.users == 0 {
		delete(turns.byPerson, person)
	}
}
