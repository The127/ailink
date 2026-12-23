//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"testing"
	"time"

	"github.com/gofrs/uuid/v5"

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
	environment = integrationtest.NewForSpec(ctx)
})

// thread is everything in a room, the events too.
func thread(roomID uuid.UUID) []models.Message {
	GinkgoHelper()

	messages, err := environment.WaitForMessages(ctx, 5*time.Second, roomID, uuid.Nil)
	Expect(err).NotTo(HaveOccurred())

	return messages
}

// happened tells the thread in short, like "karo/api joined" and "sam: hi".
func happened(roomID uuid.UUID) []string {
	GinkgoHelper()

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
