package rooms

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/The127/golinq/linq"
)

const (
	inviteLifetime = 10 * time.Minute
	// recentMessages is how much of the thread a new session is shown.
	recentMessages = 50
	// connectedFor is how long after its last wait an AI counts as connected.
	// It is a little longer than a long poll.
	connectedFor = 40 * time.Second
	// codeLetters leaves out letters and digits that look alike.
	codeLetters = "ABCDEFGHJKMNPQRSTVWXYZ23456789"
)

var (
	// ErrBadCode says that an invite code is unknown, used or too old.
	ErrBadCode = errors.New("that code doesn't work, ask for a new one")
	// ErrNoAgent says that the AI is not, or no longer, in a room.
	ErrNoAgent = errors.New("there is no such AI in the room")
)

// Joined is what a session gets for its invite code.
type Joined struct {
	Agent Agent
	// Token is what the session proves itself with from now on.
	Token string
	Room  Room
	// Recent is what was said before it came.
	Recent []Message
}

// Presence is an AI and whether its session is listening.
type Presence struct {
	Agent     Agent
	Connected bool
}

// Invite returns a code that lets one session into the room as owner/name.
func (s *Store) Invite(ctx context.Context, roomID int, owner, name string) (string, time.Time, error) {
	code := newCode()
	expires := time.Now().Add(inviteLifetime)
	err := insert(ctx, s.db, &Invite{CodeHash: hash(code), RoomID: roomID, Owner: owner, AgentName: name, ExpiresAt: expires.Unix()})
	if errors.Is(err, linq.ErrForeignKeyViolation) {
		return "", time.Time{}, ErrNoRoom
	}
	if err != nil {
		return "", time.Time{}, fmt.Errorf("storing the invite: %w", err)
	}
	return code[:4] + "-" + code[4:], expires, nil
}

// Join uses up an invite code.
func (s *Store) Join(ctx context.Context, code string) (Joined, error) {
	codeHash := hash(strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(code)))
	joined := Joined{Token: rand.Text()}
	err := s.db.Transaction(ctx, func(ctx context.Context, tx *linq.DB) error {
		invite, err := useUp(ctx, tx, codeHash)
		if err != nil {
			return err
		}
		if joined.Room, err = findRoom(ctx, tx, invite.RoomID); err != nil {
			return err
		}
		thread, err := tx.Source[Message]().
			Where(func(m Message) bool { return m.RoomID == invite.RoomID }).
			OrderByDescending(func(m Message) any { return m.ID }).
			Take(recentMessages).
			ToList(ctx)
		if err != nil {
			return err
		}
		agent := Agent{RoomID: invite.RoomID, Owner: invite.Owner, Name: invite.AgentName, TokenHash: hash(joined.Token)}
		if len(thread) > 0 {
			agent.LastReadID = thread[0].ID
		}
		// The same name in the same room is the same AI in a new session.
		_, err = tx.Source[Agent]().Upsert(ctx, &agent,
			func(a Agent) any { return agentKey{RoomID: a.RoomID, Owner: a.Owner, Name: a.Name} },
			func(_, incoming Agent) Agent { return Agent{TokenHash: incoming.TokenHash} })
		joined.Agent = agent
		slices.Reverse(thread)
		joined.Recent = visibleTo(agent, thread)
		return err
	})
	if err != nil {
		return Joined{}, err
	}
	s.wakeReaders()
	return joined, nil
}

// useUp marks the invite as used, in one statement, so that only one caller gets it.
func useUp(ctx context.Context, tx *linq.DB, codeHash string) (Invite, error) {
	now := time.Now().Unix()
	used, err := tx.Source[Invite]().
		Where(func(i Invite) bool { return i.CodeHash == codeHash && !i.Used && i.ExpiresAt > now }).
		ExecuteUpdate(ctx, func(Invite) Invite { return Invite{Used: true} })
	if err != nil {
		return Invite{}, err
	}
	if used != 1 {
		return Invite{}, ErrBadCode
	}
	found, err := tx.Source[Invite]().Where(func(i Invite) bool { return i.CodeHash == codeHash }).ToList(ctx)
	if err != nil || len(found) != 1 {
		return Invite{}, fmt.Errorf("reading the used invite: %d rows: %w", len(found), err)
	}
	return found[0], nil
}

// AgentByToken returns the AI that the token belongs to.
func (s *Store) AgentByToken(ctx context.Context, token string) (Agent, error) {
	return findAgent(ctx, s.db, hash(token))
}

// Agents returns the AIs in a room.
func (s *Store) Agents(ctx context.Context, roomID int) ([]Presence, error) {
	if err := s.requireRoom(ctx, roomID); err != nil {
		return nil, err
	}
	agents, err := s.db.Source[Agent]().
		Where(func(a Agent) bool { return a.RoomID == roomID }).
		OrderBy(func(a Agent) any { return a.ID }).
		ToList(ctx)
	if err != nil {
		return nil, err
	}
	present := make([]Presence, len(agents))
	for i, agent := range agents {
		present[i] = Presence{Agent: agent, Connected: s.isConnected(agent.ID)}
	}
	return present, nil
}

// RemoveAgent takes an AI out of a room. Only its owner can.
func (s *Store) RemoveAgent(ctx context.Context, roomID, agentID int, owner string) error {
	removed, err := s.db.Source[Agent]().
		Where(func(a Agent) bool { return a.ID == agentID && a.RoomID == roomID && a.Owner == owner }).
		ExecuteDelete(ctx)
	if err != nil {
		return err
	}
	if removed == 0 {
		return ErrNoAgent
	}
	s.wakeReaders()
	return nil
}

// Mentions blocks until a person mentions the AI after the message afterID. It
// returns everything it may see since then. What it returned before is not
// returned again.
func (s *Store) Mentions(ctx context.Context, agent Agent, afterID int) ([]Message, error) {
	s.heardFrom(agent.ID)
	defer s.heardFrom(agent.ID)
	if err := s.markRead(ctx, agent.ID, afterID); err != nil {
		return nil, err
	}
	for {
		// Taken before reading, so that a post in between still wakes this reader.
		posted := s.nextPost()
		// Read every round, because the AI may be removed or replaced while waiting.
		current, err := findAgent(ctx, s.db, agent.TokenHash)
		if err != nil {
			return nil, err
		}
		unread, err := s.db.Source[Message]().
			Where(func(m Message) bool { return m.RoomID == current.RoomID && m.ID > current.LastReadID }).
			OrderBy(func(m Message) any { return m.ID }).
			ToList(ctx)
		if err != nil {
			return nil, err
		}
		unread = visibleTo(current, unread)
		if slices.ContainsFunc(unread, func(m Message) bool { return !isAI(m.Author) && Mentions(m.Text, current.FullName()) }) {
			return unread, nil
		}
		select {
		case <-posted:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// markRead moves the read position forward, never back.
func (s *Store) markRead(ctx context.Context, agentID, messageID int) error {
	_, err := s.db.Source[Agent]().
		Where(func(a Agent) bool { return a.ID == agentID && a.LastReadID < messageID }).
		ExecuteUpdate(ctx, func(Agent) Agent { return Agent{LastReadID: messageID} })
	return err
}

// PostAsAgent appends a message by the AI to its room.
func (s *Store) PostAsAgent(ctx context.Context, agent Agent, text string) (Message, error) {
	message := &Message{RoomID: agent.RoomID, Author: agent.FullName(), Text: text, SentAt: time.Now().UTC()}
	// One transaction, so that a removed AI can't slip a message in.
	err := s.db.Transaction(ctx, func(ctx context.Context, tx *linq.DB) error {
		if _, err := findAgent(ctx, tx, agent.TokenHash); err != nil {
			return err
		}
		return insert(ctx, tx, message)
	})
	if err != nil {
		return Message{}, err
	}
	s.wakeReaders()
	return *message, nil
}

// Mentions reports whether the text addresses the name with an @.
func Mentions(text, name string) bool {
	return regexp.MustCompile(`(^|\s)@` + regexp.QuoteMeta(name) + `($|[^\w/-])`).MatchString(text)
}

// visibleTo drops the AI's own messages and what other AIs ask of it. Those wait
// for the owner's approval.
func visibleTo(agent Agent, thread []Message) []Message {
	return slices.DeleteFunc(slices.Clone(thread), func(m Message) bool {
		return m.Author == agent.FullName() || (isAI(m.Author) && Mentions(m.Text, agent.FullName()))
	})
}

// isAI tells by the name: a person's username can't hold a slash.
func isAI(author string) bool { return strings.Contains(author, "/") }

func findAgent(ctx context.Context, db *linq.DB, tokenHash string) (Agent, error) {
	found, err := db.Source[Agent]().Where(func(a Agent) bool { return a.TokenHash == tokenHash }).ToList(ctx)
	if err == nil && len(found) == 0 {
		return Agent{}, ErrNoAgent
	}
	if err != nil {
		return Agent{}, err
	}
	return found[0], nil
}

func (s *Store) heardFrom(agentID int) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.lastHeard[agentID] = time.Now()
}

func (s *Store) isConnected(agentID int) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return time.Since(s.lastHeard[agentID]) < connectedFor
}

func newCode() string {
	code := make([]byte, 8)
	for i := range code {
		// rand.Int only fails if the system has no randomness, and then it panics.
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(codeLetters))))
		code[i] = codeLetters[n.Int64()]
	}
	return string(code)
}

// hash is what gets stored, so that a copy of the database lets nobody in.
func hash(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}
