package db_test

import (
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// After the migration a published form that copied a Segment's Condition pins the Segment's first
// version (ADR 0316); a draft and a form with no Segment audience pin nothing.
func TestTheOnsiteFormSegmentPinMigrationPinsPublishedFormsToVersionOne(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "onsite_form_segment_pin", "testdata/onsite_form_segment_pin")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	s := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB))).Scoped(1)
	pinned, err := s.OnsiteFormVersion().Get(ctx, 1)
	require.NoError(t, err)
	require.NotNil(t, pinned.SegmentVersion)
	assert.EqualValues(t, 1, *pinned.SegmentVersion)
	for _, id := range []int64{2, 3} {
		version, err := s.OnsiteFormVersion().Get(ctx, id)
		require.NoError(t, err)
		assert.Nil(t, version.SegmentVersion, "version %d", id)
	}
}
