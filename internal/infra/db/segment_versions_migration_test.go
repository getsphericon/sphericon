package db_test

import (
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/ent/segmentversion"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// After the migration every Segment has version 1, equal to its Condition (ADR 0316), whether it is
// kept or archived and whether its Condition was ever changed.
func TestTheSegmentVersionsMigrationMakesVersionOneOfEverySegment(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "segment_versions", "testdata/segment_versions")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	s := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB))).Scoped(1)
	for _, id := range []int64{1, 2} {
		stored, err := s.Segment().QueryWithArchived().Where(segment.ID(id)).Only(ctx)
		require.NoError(t, err)
		versions, err := s.SegmentVersion().Query().Where(segmentversion.SegmentID(id)).Order(ent.Asc(segmentversion.FieldNumber)).All(ctx)
		require.NoError(t, err)
		numbers := lo.Map(versions, func(v *ent.SegmentVersion, _ int) int64 { return v.Number })
		assert.Equal(t, []int64{1}, numbers, "segment %d", id)
		assert.EqualValues(t, 1, stored.Version)
		assert.Equal(t, stored.Condition, versions[0].Condition)
		assert.Nil(t, versions[0].Kind, "nobody wrote a version the migration made")
	}
}
