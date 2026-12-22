package models

import "github.com/The127/golinq/linq"

type agentConfiguration struct{}

func (agentConfiguration) Configure(builder *linq.EntityBuilder[Agent]) {
	builder.HasIndex(func(a Agent) any { return AgentKey{RoomID: a.RoomID, Owner: a.Owner, Name: a.Name} }).IsUnique()
	builder.HasIndex(func(a Agent) any { return a.TokenHash }).IsUnique()
}

type inviteConfiguration struct{}

func (inviteConfiguration) Configure(builder *linq.EntityBuilder[Invite]) {
	builder.HasIndex(func(i Invite) any { return i.CodeHash }).IsUnique()
}

// ConfigureModel tells golinq what the database holds.
func ConfigureModel(db *linq.DB) error {
	db.Entity[Room]()
	db.Entity[Message]()

	if err := db.Apply(agentConfiguration{}); err != nil {
		return err
	}

	return db.Apply(inviteConfiguration{})
}
