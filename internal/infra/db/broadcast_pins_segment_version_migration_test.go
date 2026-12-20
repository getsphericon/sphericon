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

// After the migration a Broadcast that held a copy of its Segment's Condition pins version 1 of the
// Segment, and a draft, which held none, pins nothing (ADR 0316).
func TestTheBroadcastPinsMigrationPinsVersionOneOfAnArmedBroadcast(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "broadcast_pins_segment_version", "testdata/broadcast_pins_segment_version")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	s := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB))).Scoped(1)
	armed, err := s.Broadcast().Get(ctx, 1)
	require.NoError(t, err)
	require.NotNil(t, armed.SegmentVersion)
	assert.EqualValues(t, 1, *armed.SegmentVersion)
	draft, err := s.Broadcast().Get(ctx, 2)
	require.NoError(t, err)
	assert.Nil(t, draft.SegmentVersion)
}
