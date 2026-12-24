//go:build integration

package commands_test

import (
	"ailink/internal/server/models"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// What the specs of permission requests share.

const (
	// askedSecret is what must not stay in the database's files.
	askedSecret  = "hunter2-is-my-password"
	askedCommand = `{ "command": "echo ` + askedSecret + `" }`
)

// askPermission asks karo, or whoever owns the AI, whether the session may run askedCommand.
func askPermission(agent models.Agent) uuid.UUID {
	GinkgoHelper()

	requestID, err := environment.AskPermission(ctx, agent, askedCommand, true)
	Expect(err).NotTo(HaveOccurred())

	return requestID
}

func expectNoVerdict(agent models.Agent, requestID uuid.UUID, refusal error) {
	GinkgoHelper()

	verdict, err := environment.WaitForVerdict(ctx, 50*time.Millisecond, agent, requestID)
	Expect(err).To(MatchError(refusal))
	Expect(verdict).To(BeEmpty())
}

// roomWithAgent opens a room that karo/api has joined.
func roomWithAgent() (uuid.UUID, models.Agent) {
	GinkgoHelper()

	roomID, err := environment.Room(ctx, "login")
	Expect(err).NotTo(HaveOccurred())

	return roomID, rejoin(roomID)
}

// rejoin gives karo/api a new session in the room.
func rejoin(roomID uuid.UUID) models.Agent {
	GinkgoHelper()

	joined, err := environment.Join(ctx, roomID, "karo", "api")
	Expect(err).NotTo(HaveOccurred())

	return joined.Agent
}

func storedPermissionRequests() []models.PermissionRequest {
	GinkgoHelper()

	requests, err := environment.DB.NewSession().Source[models.PermissionRequest]().AsNoTracking().ToList(ctx)
	Expect(err).NotTo(HaveOccurred())

	return requests
}
