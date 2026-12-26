package models

import "github.com/The127/golinq/linq"

type roomConfiguration struct{}

func (roomConfiguration) Configure(builder *linq.EntityBuilder[Room]) {
	// Of two people who close or open the room at once, the second must see what the first did.
	builder.Property(func(room Room) any { return room.Version }).IsVersion()
}

type messageConfiguration struct{}

func (messageConfiguration) Configure(builder *linq.EntityBuilder[Message]) {
	configureEntryKind(builder)
	builder.HasCheckConstraint("ck_messages_over_limit_for", func(message Message) bool {
		return message.OverLimitFor == "" || message.Kind == WrittenEntry
	})
	builder.HasKey(func(message Message) any { return message.Position })
	builder.HasIndex(func(message Message) any { return message.ID }).IsUnique()
	// Finds the newest messages of one room without reading those of the others.
	builder.HasIndex(func(message Message) any {
		return PositionInRoom{RoomID: message.RoomID, Position: message.Position}
	})
	// The database lets a question be approved once for each AI. Messages that
	// approve nothing don't collide, because NULLs are all different.
	builder.HasIndex(func(message Message) any {
		return Approval{Approves: message.Approves, ApprovesFor: message.ApprovesFor}
	}).IsUnique().WithError(ErrApproved)
	// A message is deleted once.
	builder.HasIndex(func(message Message) any { return message.Deletes }).IsUnique().WithError(ErrDeleted)
	// A question has one answer.
	builder.HasIndex(func(message Message) any { return message.Answers }).IsUnique().WithError(ErrAnswered)
}

type roomMemberConfiguration struct{}

func (roomMemberConfiguration) Configure(builder *linq.EntityBuilder[RoomMember]) {
	builder.HasIndex(func(member RoomMember) any {
		return PersonInRoom{RoomID: member.RoomID, Person: member.Person}
	}).IsUnique()
	// One person at most manages a room.
	builder.HasIndex(func(member RoomMember) any { return member.RoomID }).IsUnique().HasFilter("manages")
	// Finds the rooms of one person.
	builder.HasIndex(func(member RoomMember) any { return member.Person })
	builder.Property(func(member RoomMember) any { return member.Version }).IsVersion()
}

type imageConfiguration struct{}

func (imageConfiguration) Configure(builder *linq.EntityBuilder[Image]) {
	// Finds the images of a message, and gives each its own place.
	builder.HasIndex(func(image Image) any {
		return ImagePlace{MessagePosition: image.MessagePosition, Place: image.Place}
	}).IsUnique()
	// Adds up the images of a person without reading the images themselves.
	builder.HasIndex(func(image Image) any { return ImageSize{Person: image.Person, Size: image.Size} })
}

type privateMessageConfiguration struct{}

func (privateMessageConfiguration) Configure(builder *linq.EntityBuilder[PrivateMessage]) {
	builder.HasKey(func(message PrivateMessage) any { return message.Position })
	builder.HasIndex(func(message PrivateMessage) any { return message.ID }).IsUnique()
	builder.HasIndex(func(message PrivateMessage) any {
		return PositionInPrivateChat{AgentID: message.AgentID, Position: message.Position}
	})
	// A message is deleted once.
	builder.HasIndex(func(message PrivateMessage) any { return message.Deletes }).IsUnique().WithError(ErrDeleted)
}

type agentConfiguration struct{}

func (agentConfiguration) Configure(builder *linq.EntityBuilder[Agent]) {
	builder.HasIndex(func(agent Agent) any { return AgentKey{RoomID: agent.RoomID, Owner: agent.Owner, Name: agent.Name} }).IsUnique()
	builder.HasIndex(func(agent Agent) any { return agent.SessionID }).IsUnique()
	// A save that read the AI before someone removed or replaced it must fail.
	builder.Property(func(agent Agent) any { return agent.Version }).IsVersion()
}

type agentSessionConfiguration struct{}

func (agentSessionConfiguration) Configure(builder *linq.EntityBuilder[AgentSession]) {
	builder.HasIndex(func(agentSession AgentSession) any { return agentSession.TokenHash }).IsUnique()
	// A session must not be replaced with a read position that is out of date.
	builder.Property(func(agentSession AgentSession) any { return agentSession.Version }).IsVersion()
}

type ignoredQuestionConfiguration struct{}

func (ignoredQuestionConfiguration) Configure(builder *linq.EntityBuilder[IgnoredQuestion]) {
	builder.HasIndex(func(ignored IgnoredQuestion) any {
		return IgnoredQuestionKey{MessagePosition: ignored.MessagePosition, AgentFullName: ignored.AgentFullName}
	}).IsUnique()
}

type ownerSettingsConfiguration struct{}

func (ownerSettingsConfiguration) Configure(builder *linq.EntityBuilder[OwnerSettings]) {
	// golinq would add another s.
	builder.ToTable("owner_settings")
	builder.HasIndex(func(settings OwnerSettings) any { return settings.Owner }).IsUnique()
	builder.HasCheckConstraint("ck_owner_settings_own_agents_talk_limit", func(settings OwnerSettings) bool {
		return settings.OwnAgentsTalkLimit >= SmallestOwnAgentsTalkLimit && settings.OwnAgentsTalkLimit <= LargestOwnAgentsTalkLimit
	}).WithError(ErrBadOwnAgentsTalkLimit)
}

type ownerRoomSettingsConfiguration struct{}

func (ownerRoomSettingsConfiguration) Configure(builder *linq.EntityBuilder[OwnerRoomSettings]) {
	builder.ToTable("owner_room_settings")
	builder.HasIndex(func(settings OwnerRoomSettings) any {
		return OwnerRoomKey{RoomID: settings.RoomID, Owner: settings.Owner}
	}).IsUnique()
}

type personReadPositionConfiguration struct{}

func (personReadPositionConfiguration) Configure(builder *linq.EntityBuilder[PersonReadPosition]) {
	builder.HasIndex(func(readPosition PersonReadPosition) any {
		return PersonInRoom{RoomID: readPosition.RoomID, Person: readPosition.Person}
	}).IsUnique()
}

type ownerRoomTalkConfiguration struct{}

func (ownerRoomTalkConfiguration) Configure(builder *linq.EntityBuilder[OwnerRoomTalk]) {
	builder.HasIndex(func(talk OwnerRoomTalk) any {
		return OwnerRoomKey{RoomID: talk.RoomID, Owner: talk.Owner}
	}).IsUnique()
}

type ownerConfiguration struct{}

func (ownerConfiguration) Configure(builder *linq.EntityBuilder[Owner]) {
	builder.HasKey(func(owner Owner) any { return owner.Name })
}

type inviteConfiguration struct{}

func (inviteConfiguration) Configure(builder *linq.EntityBuilder[Invite]) {
	builder.HasIndex(func(invite Invite) any { return invite.CodeHash }).IsUnique()
	// Two sessions that join with one code must not both use it up.
	builder.Property(func(invite Invite) any { return invite.Version }).IsVersion()
}

type permissionRequestConfiguration struct{}

func (permissionRequestConfiguration) Configure(builder *linq.EntityBuilder[PermissionRequest]) {
	// Of two verdicts at once, the second must see the first.
	builder.Property(func(request PermissionRequest) any { return request.Version }).IsVersion()
}

// ConfigureModel tells golinq what the database holds.
func ConfigureModel(db *linq.DB) error {
	if err := db.Apply(roomConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(roomMemberConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(messageConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(imageConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(agentConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(privateMessageConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(agentSessionConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(ignoredQuestionConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(ownerSettingsConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(ownerRoomSettingsConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(personReadPositionConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(ownerRoomTalkConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(ownerConfiguration{}); err != nil {
		return err
	}

	if err := db.Apply(permissionRequestConfiguration{}); err != nil {
		return err
	}

	return db.Apply(inviteConfiguration{})
}
