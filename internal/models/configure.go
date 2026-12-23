package models

import "github.com/The127/golinq/linq"

type messageConfiguration struct{}

func (messageConfiguration) Configure(builder *linq.EntityBuilder[Message]) {
	builder.HasKey(func(m Message) any { return m.Position })
	builder.HasIndex(func(m Message) any { return m.ID }).IsUnique()
	// The database lets a question be approved once for each AI. Messages that
	// approve nothing don't collide, because NULLs are all different.
	builder.HasIndex(func(m Message) any { return Approval{Approves: m.Approves, ApprovesFor: m.ApprovesFor} }).IsUnique()
}

type agentConfiguration struct{}

func (agentConfiguration) Configure(builder *linq.EntityBuilder[Agent]) {
	builder.HasIndex(func(a Agent) any { return AgentKey{RoomID: a.RoomID, Owner: a.Owner, Name: a.Name} }).IsUnique()
	builder.HasIndex(func(a Agent) any { return a.TokenHash }).IsUnique()
	// A save that read the AI before someone removed or replaced it must fail.
	builder.Property(func(a Agent) any { return a.Version }).IsVersion()
}

type inviteConfiguration struct{}

func (inviteConfiguration) Configure(builder *linq.EntityBuilder[Invite]) {
	builder.HasIndex(func(i Invite) any { return i.CodeHash }).IsUnique()
	// Two sessions that join with one code must not both use it up.
	builder.Property(func(i Invite) any { return i.Version }).IsVersion()
}

type sessionConfiguration struct{}

func (sessionConfiguration) Configure(builder *linq.EntityBuilder[Session]) {
	builder.HasIndex(func(s Session) any { return s.TokenHash }).IsUnique()
	// A refresh token works once, so only one request may renew with it.
	builder.Property(func(s Session) any { return s.Version }).IsVersion()
}

// ConfigureModel tells golinq what the database holds.
func ConfigureModel(db *linq.DB) error {
	db.Entity[Room]()

	if err := db.Apply(messageConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(agentConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(sessionConfiguration{}); err != nil {
		return err
	}

	return db.Apply(inviteConfiguration{})
}
