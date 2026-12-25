//go:build integration

package queries_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/queries"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gofrs/uuid/v5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the list of someone's own images", func() {
	var roomID uuid.UUID

	postImages := func(roomID uuid.UUID, author, text string, images ...commands.NewImage) commands.PostMessageResult {
		GinkgoHelper()

		posted, err := environment.PostImages(ctx, roomID, author, text, images...)
		Expect(err).NotTo(HaveOccurred())

		return posted
	}
	// imageOf is larger with a longer mark, because its pixels hold the mark.
	imageOf := func(description string, markLength int) commands.NewImage {
		return commands.NewImage{Content: integrationtest.Picture(strings.Repeat("x", markLength)), Description: description}
	}
	leave := func(roomID uuid.UUID, person string) {
		GinkgoHelper()

		member, err := environment.Member(ctx, roomID, person)
		Expect(err).NotTo(HaveOccurred())
		Expect(environment.RemoveMember(ctx, member, person)).To(Succeed())
	}
	listFor := func(person string) queries.ListOwnImagesResult {
		GinkgoHelper()

		list, err := environment.OwnImages(ctx, person)
		Expect(err).NotTo(HaveOccurred())

		return list
	}

	BeforeEach(func() {
		var err error

		roomID, err = environment.Room(ctx, "login", "sam")
		Expect(err).NotTo(HaveOccurred())
	})

	It("is empty for someone who added none", func() {
		Expect(listFor("sam")).To(Equal(queries.ListOwnImagesResult{Images: []queries.OwnImage{}, SpaceBytes: integrationtest.ImageSpace}))
	})

	It("has the images of every room, the largest first, with what the person knows of each", func() {
		otherRoomID, err := environment.Room(ctx, "deploy", "sam")
		Expect(err).NotTo(HaveOccurred())

		small, large := imageOf("small", 1_001), imageOf("large", 3_000)
		posted := postImages(roomID, "sam", "look", small)

		environment.SetTime(integrationtest.Start.Add(time.Hour))
		postImages(otherRoomID, "sam", "and here", large)

		list := listFor("sam")

		Expect(list.Images).To(HaveExactElements(
			And(HaveField("Description", "large"), HaveField("Size", len(large.Content)), HaveField("RoomName", HaveValue(Equal("deploy"))),
				HaveField("SentAt", BeTemporally("==", integrationtest.Start.Add(time.Hour)))),
			And(HaveField("Description", "small"), HaveField("Size", len(small.Content)), HaveField("RoomName", HaveValue(Equal("login"))),
				HaveField("SentAt", BeTemporally("==", integrationtest.Start)), HaveField("ID", posted.Images[posted.Message.ID][0].ID)),
		))
		Expect(list.UsedBytes).To(Equal(len(small.Content) + len(large.Content)))
		Expect(list.HasMore).To(BeFalse())
	})

	It("has nobody else's images and doesn't count them", func() {
		postImages(roomID, "karo", "look", imageOf("by karo", 1))

		for _, person := range []string{"sam", "sa", "Karo", "karo/api", ""} {
			Expect(listFor(person)).To(And(HaveField("Images", BeEmpty()), HaveField("UsedBytes", 0)), person)
		}
	})

	It("keeps an image in a room that the person left, and says nothing else about the room", func() {
		image := imageOf("mine", 1)
		posted := postImages(roomID, "sam", "the text", image)

		leave(roomID, "sam")
		postImages(roomID, "karo", "after sam left", imageOf("by karo", 1))

		list := listFor("sam")

		Expect(list).To(Equal(queries.ListOwnImagesResult{
			Images:    []queries.OwnImage{{ID: posted.Images[posted.Message.ID][0].ID, Description: "mine", Size: len(image.Content), SentAt: integrationtest.Start}},
			UsedBytes: len(image.Content), SpaceBytes: integrationtest.ImageSpace,
		}))
	})

	It("names the room again once the person is back in it", func() {
		postImages(roomID, "sam", "look", imageOf("mine", 1))
		leave(roomID, "sam")

		_, err := environment.InvitePerson(ctx, roomID, "karo", "sam")
		Expect(err).NotTo(HaveOccurred())

		Expect(listFor("sam").Images).To(HaveExactElements(HaveField("RoomName", HaveValue(Equal("login")))))
	})

	It("stops at the 100 largest, says that there are more and counts them all", func() {
		total := 0

		postImage := func(markLength int) {
			image := imageOf(fmt.Sprintf("%d wide", markLength), markLength)
			total += len(image.Content)
			postImages(roomID, "sam", "look", image)
		}

		for index := range 100 {
			postImage(1_100 + index)
		}

		Expect(listFor("sam")).To(And(HaveField("Images", HaveLen(100)), HaveField("HasMore", false)), "exactly 100 are all")

		postImage(1_001)

		list := listFor("sam")

		Expect(list.Images).To(And(HaveLen(100), Not(ContainElement(HaveField("Description", "1001 wide")))))
		Expect(list.Images[0].Description).To(Equal("1199 wide"))
		Expect(list.HasMore).To(BeTrue())
		Expect(list.UsedBytes).To(Equal(total))
	})

	It("forgets the images of a message that is deleted", func() {
		posted := postImages(roomID, "sam", "look", imageOf("one", 1), imageOf("two", 1))
		Expect(environment.Delete(ctx, posted.Message, "sam")).To(Succeed())

		Expect(listFor("sam")).To(And(HaveField("Images", BeEmpty()), HaveField("UsedBytes", 0)))
	})

	It("never names the room after the person left, also for who asks at that moment", func() {
		postImages(roomID, "sam", "look", imageOf("mine", 1))

		errs := integrationtest.AtOnce(8, func(index int) error {
			if index == 0 {
				member, err := environment.Member(ctx, roomID, "sam")
				if err != nil {
					return err
				}

				if err := environment.RemoveMember(ctx, member, "sam"); err != nil {
					return err
				}
			}

			list, err := environment.OwnImages(ctx, "sam")
			if err != nil {
				return err
			}

			if len(list.Images) != 1 {
				return fmt.Errorf("the list has %d images", len(list.Images))
			}

			if index == 0 && list.Images[0].RoomName != nil {
				return errors.New("the room was named after sam left")
			}

			return nil
		})

		Expect(errs).To(HaveEach(Succeed()))
	})
})
