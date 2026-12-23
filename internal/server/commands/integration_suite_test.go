//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"ailink/internal/server/queries"
	"context"
	"testing"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/mediatr"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	environment *integrationtest.Environment
	ctx         context.Context
)

func TestCommands(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "commands")
}

var _ = BeforeEach(func(specContext SpecContext) {
	ctx = context.WithoutCancel(specContext)

	var err error

	environment, err = integrationtest.New(ctx, GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(environment.Close)
})

// thread is everything in a room, the events too.
func thread(roomID uuid.UUID) []models.Message {
	result, err := mediatr.Send[queries.WaitMessagesResult](ctx, environment.Mediator, queries.WaitMessages{RoomID: roomID})
	Expect(err).NotTo(HaveOccurred())

	return result.Messages
}

// happened tells the thread in short, like "karo/api joined" and "sam: hi".
func happened(roomID uuid.UUID) []string {
	var lines []string

	for _, message := range thread(roomID) {
		if message.Event != nil {
			lines = append(lines, message.Author+" "+*message.Event)
		} else {
			lines = append(lines, message.Author+": "+message.Text)
		}
	}

	return lines
}
