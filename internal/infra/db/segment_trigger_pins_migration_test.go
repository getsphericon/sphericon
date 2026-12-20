package db_test

import (
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// After the migration a Segment entry Trigger names its Segment and no copy (ADR 0316): each version
// that was live pins version 1, the draft pins none, and an entry names the version instead of the
// Revision.
func TestTheSegmentTriggerPinsMigrationPinsVersionOneOfEveryLiveTrigger(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "segment_trigger_pins_version", "testdata/segment_trigger_pins_version")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	s := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB))).Scoped(1)
	versions, err := s.AutomationVersion().Query().Order(ent.Asc(automationversion.FieldID)).All(ctx)
	require.NoError(t, err)
	pins := lo.Map(versions, func(v *ent.AutomationVersion, _ int) [2]int64 {
		return [2]int64{lo.FromPtr(v.TriggerSegmentID), lo.FromPtr(v.TriggerSegmentVersion)}
	})
	assert.Equal(t, [][2]int64{{1, 1}, {1, 1}, {1, 0}, {0, 0}}, pins, "superseded and live pin 1, the draft follows, an Event Trigger names none")

	run, err := s.AutomationRun().Query().Where(automationrun.ID(1)).Only(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, 1, run.SegmentEntry.Version)
	assert.Equal(t, "2026-01-02T10:00:00Z", run.SegmentEntry.ObservedAt.UTC().Format("2006-01-02T15:04:05Z"))
	skip, err := s.AutomationSkippedEntry().Query().Where(automationskippedentry.ID(1)).Only(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, 1, skip.SegmentEntry.Version)
}
