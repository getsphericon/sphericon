package broadcasts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// Scheduling a draft copies its Segment's Condition (ADR 0065): one to the Segment of all Contacts,
// which has no tests, holds the empty group, which matches every Contact (ADR 0169).
func TestAnArmedBroadcastHoldsTheEmptyGroupForASegmentWithNoTests(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)

	require.Equal(t, int64(fixtures.SegmentAllContactsAcmeID), *env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SegmentID)
	_, err := m.Schedule(ctx, acme, fixtures.BroadcastDraftID, broadcasts.ScheduleInput{Revision: testhelper.BroadcastRevisionIn(ctx, t, acme, fixtures.BroadcastDraftID), Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})
	require.NoError(t, err)

	assert.Equal(t, &conditiontree.Segment{Group: conditiontree.Empty()}, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).Condition)
}
