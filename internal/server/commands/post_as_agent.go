package commands

import (
	"ailink/internal/server/models"
	"context"
	"fmt"
	"time"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/go-clock"
	"github.com/The127/golinq/linq"
)

// PostAsAgent appends a message by an AI to its room.
type PostAsAgent struct {
	SessionID uuid.UUID
	Text      string
	// Choices are what the AI offers its owner to choose from. Most messages have none.
	Choices []string
	// RepliesTo is the message that this one answers, if it answers one. The AI
	// has to be able to see it.
	RepliesTo *uuid.UUID
	// Images count as images of the AI's owner. Each needs a description.
	Images []NewImage
}

// PostAsAgentResult is the stored message.
type PostAsAgentResult struct {
	Message models.Message
	// Answered holds, by ID, the message that this one replies to.
	Answered map[uuid.UUID]models.Message
	// Images holds what is known about the message's images, by the ID of the message.
	Images map[uuid.UUID][]models.ImageInfo
}

// PostAsAgentHandler handles PostAsAgent.
type PostAsAgentHandler struct {
	db          *linq.DB
	clock       clock.Service
	idGenerator uuid.Generator
	ownerLimit  time.Duration
	images      messageImages
}

// NewPostAsAgentHandler returns the handler. ownerLimit is how long an owner can
// stay away before their AIs lose access. imageSpace is how many bytes all images of
// one person and their AIs can have together.
func NewPostAsAgentHandler(db *linq.DB, clock clock.Service, idGenerator uuid.Generator, ownerLimit time.Duration, imageSpace int) *PostAsAgentHandler {
	return &PostAsAgentHandler{
		db: db, clock: clock, idGenerator: idGenerator, ownerLimit: ownerLimit, images: messageImages{idGenerator: idGenerator, space: imageSpace},
	}
}

// Handle stores the message, but only if the session still speaks for the AI and
// has access. The token was checked before the text arrived, and a slow sender
// could take days for the text. The
// save raises the AI's version, so it fails if the AI was removed or got a new
// session since it was read. It also notes that the AI has answered what its
// session got. The session has a version too, so a MarkRead in between isn't lost.
//
// The same transaction decides whether the message goes through to other AIs of
// the same owner, so the limit and the owner's choice hold also if several AIs
// post, or the owner changes the choice, at that moment. It also stores the images, so
// a refused message leaves none behind.
func (handler *PostAsAgentHandler) Handle(ctx context.Context, command PostAsAgent) (PostAsAgentResult, error) {
	choices, err := models.ParseChoices(command.Choices)
	if err != nil {
		return PostAsAgentResult{}, err
	}

	images, err := handler.images.parse(command.Images)
	if err != nil {
		return PostAsAgentResult{}, err
	}

	if err := requireDescriptions(images); err != nil {
		return PostAsAgentResult{}, err
	}

	id, err := newID(handler.idGenerator, "the message")
	if err != nil {
		return PostAsAgentResult{}, err
	}

	var result PostAsAgentResult

	err = handler.db.Transaction(ctx, func(ctx context.Context, transaction *linq.DB) error {
		stored, err := handler.store(ctx, transaction, id, command, choices)
		if err != nil {
			return err
		}

		result = stored
		result.Images, err = handler.images.store(ctx, transaction, stored.Message, stored.Message.AuthorsOwner(), images)

		return err
	})
	if err != nil {
		return PostAsAgentResult{}, err
	}

	return result, nil
}

func (handler *PostAsAgentHandler) store(ctx context.Context, transaction *linq.DB, id uuid.UUID, command PostAsAgent, choices []string) (PostAsAgentResult, error) {
	var (
		message  *models.Message
		answered map[uuid.UUID]models.Message
	)

	err := saveWithRetry(ctx, transaction, "storing the message", func(session *linq.Session) error {
		wanted := models.AgentWithSession(command.SessionID)

		agent, err := session.Source[models.Agent]().
			Where(wanted).
			Where(models.AgentHasAccess(transaction, models.OwnerAwaySince(handler.clock.Now(), handler.ownerLimit))).
			Include(func(storedAgent models.Agent) any { return storedAgent.Session }).
			First(ctx)
		if err != nil {
			return models.AgentAccessError(ctx, transaction, wanted, err)
		}

		agentSession, err := sessionOf(agent)
		if err != nil {
			return err
		}

		agentSession.AnsweredPosition = agentSession.LastReadPosition

		if err := session.RaiseVersion(agent); err != nil {
			return fmt.Errorf("raising the version of the AI: %w", err)
		}

		message = &models.Message{
			ID: id, Kind: models.WrittenEntry, RoomID: agent.RoomID, Author: agent.FullName(), Text: command.Text, SentAt: handler.clock.Now().UTC(), RepliesTo: command.RepliesTo,
		}

		if answered, err = models.AnsweredVisibleTo(ctx, session, *agent, []models.Message{*message}); err != nil {
			return err
		}

		if err := requireAnswered(*message, answered); err != nil {
			return err
		}

		message.Offer(choices)

		letThrough, err := ownAgentsToLetThrough(ctx, transaction, handler.idGenerator, *message)
		if err != nil {
			return err
		}

		message.LetThrough(letThrough)

		if err := session.Add(message); err != nil {
			return fmt.Errorf("storing the message: %w", err)
		}

		return nil
	})
	if err != nil {
		return PostAsAgentResult{}, err
	}

	return PostAsAgentResult{Message: *message, Answered: answered}, nil
}
