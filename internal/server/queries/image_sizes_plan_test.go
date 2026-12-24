package queries

import (
	"ailink/internal/server/models"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Every message with images adds up what its author has stored, up to hundreds of
// megabytes. A covering index holds the sizes, so SQLite doesn't read the images.
func TestAddingUpImagesReadsOnlyTheIndex(t *testing.T) {
	t.Parallel()

	// arrange
	planned := newPlannedDatabase(t)

	// act
	plan := planned.planOf(t, models.ImageSizesOf(planned.database.DB, "karo"))

	// assert
	assert.Contains(t, plan, "USING COVERING INDEX ix_images_person_size (person=?)")
	assert.NotContains(t, plan, "SCAN")
}
