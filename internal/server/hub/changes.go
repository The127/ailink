package hub

import (
	"slices"
	"strconv"
	"strings"
)

// List is something that the browser shows and loads as a whole.
type List string

// These are the lists. The browser knows them by the same names.
const (
	Rooms              List = "rooms"
	Members            List = "members"
	Agents             List = "agents"
	Questions          List = "questions"
	PermissionRequests List = "permission-requests"
	Mentions           List = "mentions"
	PrivateNews        List = "private-news"
)

var allLists = []List{Rooms, Members, Agents, Questions, PermissionRequests, Mentions, PrivateNews}

// changesFor is what changed for one person. It counts only their own changes, so the
// number tells them nothing about rooms that they aren't in.
type changesFor struct {
	count int
	// lastOf is what count was when the list last changed.
	lastOf map[List]int
}

// ListenAs is Listen for the changes that Tell passes to the person.
func (hub *Hub) ListenAs(person string) (changed <-chan struct{}, stopListening func()) {
	return hub.listen(topic{person: person})
}

// Tell notes that the lists changed for the person, and wakes everyone who listens as
// them. The person learns that something changed, so only tell those who may know.
func (hub *Hub) Tell(person string, lists ...List) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	changes := hub.changes[person]
	if changes == nil {
		changes = &changesFor{lastOf: map[List]int{}}
		hub.changes[person] = changes
	}

	changes.count++
	for _, list := range lists {
		changes.lastOf[list] = changes.count
	}

	hub.wake(topic{person: person})
}

// ChangedSince returns the lists that changed for the person after the mark of an
// earlier call, and the mark for the next one. Every list counts as changed if the
// mark isn't from this hub, like after a restart of the server, or if it is empty.
func (hub *Hub) ChangedSince(person, mark string) (lists []List, newMark string) {
	hub.mutex.Lock()
	defer hub.mutex.Unlock()

	var changes changesFor
	if known := hub.changes[person]; known != nil {
		changes = *known
	}

	prefix := hub.startedAt + "-"
	newMark = prefix + strconv.Itoa(changes.count)

	seen, err := strconv.Atoi(strings.TrimPrefix(mark, prefix))
	if err != nil || !strings.HasPrefix(mark, prefix) || seen > changes.count {
		return slices.Clone(allLists), newMark
	}

	for _, list := range allLists {
		if changes.lastOf[list] > seen {
			lists = append(lists, list)
		}
	}

	return lists, newMark
}
