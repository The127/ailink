//go:build integration

package commands_test

import (
	"ailink/internal/server/commands"
	"ailink/internal/server/integrationtest"
	"ailink/internal/server/models"
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"

	"github.com/gofrs/uuid/v5"

	"github.com/The127/golinq/linq"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// tablesWithoutRooms hold nothing that belongs to one room.
var tablesWithoutRooms = []string{"owners", "owner_settings", "__golinq_migrations"}

// fullRoom is a room with something of it in every table.
type fullRoom struct {
	roomID     uuid.UUID
	agent      models.Agent
	agentToken string
	unusedCode string
	// imageID is an image of sam.
	imageID uuid.UUID
}

// fillRoom opens a room of karo and sam that is called mark. Everything that someone
// writes in it holds the mark.
func fillRoom(mark string) fullRoom {
	GinkgoHelper()

	succeed := func(err error) {
		GinkgoHelper()
		Expect(err).NotTo(HaveOccurred())
	}

	roomID, err := environment.Room(ctx, mark, "sam")
	succeed(err)
	joined, err := environment.Join(ctx, roomID, "karo", "api")
	succeed(err)
	unusedCode, err := environment.Invite(ctx, roomID, "sam", mark)
	succeed(err)

	posted, err := environment.PostImages(ctx, roomID, "sam", "@karo/api "+mark,
		commands.NewImage{Content: integrationtest.Picture(mark), Description: mark})
	succeed(err)
	succeed(environment.Ignore(ctx, posted.Message, "karo", "api"))
	succeed(environment.ReadUpTo(ctx, posted.Message, "karo"))

	succeed(environment.SaveRoomSettings(ctx, roomID, "karo", false))
	succeed(environment.LetOwnAgentsTalkInRoom(ctx, roomID, "karo", true))
	_, err = environment.Join(ctx, roomID, "karo", "web")
	succeed(err)
	_, err = environment.SayAs(ctx, joined.Agent, "@karo/web "+mark)
	succeed(err)

	_, err = environment.SayPrivatelyAs(ctx, joined.Agent, mark)
	succeed(err)
	_, err = environment.AskPermission(ctx, joined.Agent, mark, true)
	succeed(err)

	return fullRoom{
		roomID: roomID, agent: joined.Agent, agentToken: joined.Token, unusedCode: unusedCode,
		imageID: posted.Images[posted.Message.ID][0].ID,
	}
}

// storedRows reads every row of the tables that can hold something of a room, by table.
// It asks SQLite which tables there are, so it also finds one that came later.
func storedRows() map[string][]string {
	GinkgoHelper()

	database, err := sql.Open("sqlite", environment.Files[0])
	Expect(err).NotTo(HaveOccurred())

	defer func() { Expect(database.Close()).To(Succeed()) }()

	rows := map[string][]string{}

	tables := readRows(database, `SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`)
	Expect(tables).NotTo(BeEmpty())

	for _, table := range tables {
		if slices.Contains(tablesWithoutRooms, table) {
			continue
		}

		rows[table] = readRows(database, `SELECT * FROM "`+table+`"`)
	}

	return rows
}

func readRows(database *sql.DB, statement string) []string {
	GinkgoHelper()

	rows, err := database.QueryContext(ctx, statement)
	Expect(err).NotTo(HaveOccurred())

	defer func() { Expect(rows.Close()).To(Succeed()) }()

	columns, err := rows.Columns()
	Expect(err).NotTo(HaveOccurred())

	read := []string{}

	for rows.Next() {
		var targets []any
		for range columns {
			targets = append(targets, &sql.NullString{})
		}

		Expect(rows.Scan(targets...)).To(Succeed())

		var values []string
		for _, target := range targets {
			values = append(values, target.(*sql.NullString).String)
		}

		read = append(read, strings.Join(values, " | "))
	}

	Expect(rows.Err()).NotTo(HaveOccurred())

	return read
}

var _ = Describe("erasing deleted rooms", func() {
	deleteAndErase := func(roomID uuid.UUID) {
		GinkgoHelper()

		Expect(environment.DeleteRoom(ctx, roomID, "karo")).To(Succeed())
		Expect(environment.EraseDeletedRooms(ctx)).To(Succeed())
	}

	It("leaves nothing of the room in any table, and everything of the other rooms", func() {
		fillRoom("stays")

		before := storedRows()
		doomed := fillRoom("doomed")

		// Otherwise the comparison below would prove nothing for a table.
		for table, rows := range storedRows() {
			Expect(len(rows)).To(BeNumerically(">", len(before[table])),
				"let fillRoom put something into %s, or add it to tablesWithoutRooms if it holds nothing of a room", table)
		}

		deleteAndErase(doomed.roomID)

		Expect(storedRows()).To(Equal(before))
	})

	It("leaves nothing in the files", func() {
		doomed := fillRoom("hunter2-is-doomed")

		deleteAndErase(doomed.roomID)

		expectInNoFile("hunter2-is-doomed")
	})

	It("erases a room that has more messages than one step takes", func() {
		before := storedRows()
		doomed := fillRoom("doomed")

		for range 501 {
			Expect(environment.Say(ctx, doomed.roomID, "sam", "doomed")).To(Succeed())
		}

		_, err := environment.PostImages(ctx, doomed.roomID, "sam", "the last one", commands.NewImage{Content: integrationtest.Picture("doomed")})
		Expect(err).NotTo(HaveOccurred())

		deleteAndErase(doomed.roomID)

		Expect(storedRows()).To(Equal(before))
		expectInNoFile("doomed")
	})

	It("frees the space of the images", func() {
		stays, doomed := fillRoom("stays"), fillRoom("doomed")

		deleteAndErase(doomed.roomID)

		owned, err := environment.OwnImages(ctx, "sam")
		Expect(err).NotTo(HaveOccurred())
		Expect(owned.Images).To(HaveExactElements(HaveField("ID", stays.imageID)))
		Expect(owned.UsedBytes).To(Equal(owned.Images[0].Size))
	})

	It("goes on with a room that it didn't finish", func() {
		before := storedRows()
		doomed := fillRoom("doomed")
		Expect(environment.DeleteRoom(ctx, doomed.roomID, "karo")).To(Succeed())

		// As if the server stopped after the images.
		_, err := environment.DB.Source[models.Image]().ExecuteDelete(ctx)
		Expect(err).NotTo(HaveOccurred())

		Expect(environment.EraseDeletedRooms(ctx)).To(Succeed())

		Expect(storedRows()).To(Equal(before))
	})

	It("empties the files the next time if that failed, also without another deletion", func() {
		doomed := fillRoom("doomed")
		Expect(environment.DeleteRoom(ctx, doomed.roomID, "karo")).To(Succeed())

		errBusy := errors.New("another program is reading")
		results := []error{errBusy, nil}
		calls := 0
		handler := commands.NewEraseDeletedRoomsHandler(environment.DB, func(context.Context) error {
			calls++
			return results[calls-1]
		})

		Expect(handler.Handle(ctx, commands.EraseDeletedRooms{})).Error().To(MatchError(errBusy))
		Expect(handler.Handle(ctx, commands.EraseDeletedRooms{})).Error().NotTo(HaveOccurred())
		Expect(handler.Handle(ctx, commands.EraseDeletedRooms{})).Error().NotTo(HaveOccurred())

		Expect(calls).To(Equal(2))
	})

	It("doesn't touch the files when no room was deleted, because that can hold up the server", func() {
		fillRoom("stays")

		handler := commands.NewEraseDeletedRoomsHandler(environment.DB, func(context.Context) error {
			Fail("there was nothing to erase")
			return nil
		})

		Expect(handler.Handle(ctx, commands.EraseDeletedRooms{})).Error().NotTo(HaveOccurred())
	})

	It("can't delete a room while something still belongs to it, because the database refuses it", func() {
		roomID := fillRoom("doomed").roomID
		Expect(environment.DeleteRoom(ctx, roomID, "karo")).To(Succeed())

		session := environment.DB.NewSession()
		rooms, err := session.Source[models.Room]().ToList(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(rooms).To(HaveExactElements(HaveField("ID", roomID)))
		Expect(session.Remove(rooms[0])).To(Succeed())

		Expect(session.SaveChanges(ctx)).To(MatchError(linq.ErrForeignKeyViolation))
	})
})
