package queries

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Sorting the images, or going through the table, would read up to 500 MB of them.
func TestListingTheLargestImagesFollowsTheIndex(t *testing.T) {
	t.Parallel()

	// arrange
	planned := newPlannedDatabase(t)

	// act
	plan := planned.planOf(t, largestImagesOf(planned.database.DB, "karo", mostOwnImages))

	// assert
	assert.Contains(t, plan, "USING INDEX ix_images_person_size (person=?)")
	assert.NotContains(t, plan, "SCAN")
	assert.NotContains(t, plan, "TEMP B-TREE")
}
