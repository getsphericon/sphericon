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

// After the migration an existing erasure pins version 1, the only version a Segment had (ADR 0316).
func TestTheSegmentErasurePinsVersionMigrationPinsVersionOneOnExistingErasures(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "segment_erasure_pins_version", "testdata/segment_erasure_pins_version")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	s := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB))).Scoped(1)
	job, err := s.SegmentErasure().Get(ctx, 1)
	require.NoError(t, err)
	assert.EqualValues(t, 1, job.SegmentVersion)
}
