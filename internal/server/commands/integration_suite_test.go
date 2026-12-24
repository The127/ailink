//go:build integration

package commands_test

import (
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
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

// peopleCame are the first lines of a room that karo opened and invited sam to.
var peopleCame = []string{"karo joined", "sam joined"}

// happenedSince tells the thread in short, like "karo/api joined" and "sam: hi",
// without the lines that it starts with.
func happenedSince(start []string, roomID uuid.UUID) []string {
	GinkgoHelper()

	lines := happened(roomID)
	Expect(len(lines)).To(BeNumerically(">=", len(start)))
	Expect(lines[:len(start)]).To(Equal(start))

	return lines[len(start):]
}

// happened tells the whole thread in short, like "karo/api joined" and "sam: hi".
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

// longAway is when someone who used ailink at the start has been away for so long
// that their AIs lost access and others can take over their rooms.
var longAway = integrationtest.Start.Add(integrationtest.OwnerLimit + models.OwnerUseInterval)

// managersOf names who manages the room. There is always exactly one.
func managersOf(roomID uuid.UUID) []string {
	GinkgoHelper()

	members, err := environment.DB.Source[models.RoomMember]().ToList(ctx)
	Expect(err).NotTo(HaveOccurred())

	var names []string

	for _, member := range members {
		if member.RoomID == roomID && member.Manages {
			names = append(names, member.Person)
		}
	}

	return names
}

// expectInNoFile says that no file of the database holds the text.
func expectInNoFile(text string) {
	GinkgoHelper()

	for _, path := range environment.Files {
		data, err := fs.ReadFile(os.DirFS(filepath.Dir(path)), filepath.Base(path))
		if !errors.Is(err, fs.ErrNotExist) {
			Expect(err).NotTo(HaveOccurred())
		}

		Expect(strings.Contains(string(data), text)).To(BeFalse(), "%s holds the text", path)
	}
}
