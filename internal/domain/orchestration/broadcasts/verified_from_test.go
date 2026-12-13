package broadcasts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Broadcast already scheduled whose From leaves the verified domains is still held when it sends
// (unverified_domain): saving is not a start, and the start was legitimate. The refusal at the
// start is the site and external API's tests.
func TestAScheduledBroadcastWhoseFromLosesItsDomainIsStillHeldAtSendTime(t *testing.T) {
	d := newDelivery(t, time.Now)
	ctx := d.t.Context()
	scheduled := int64(fixtures.BroadcastDraftID)
	_, err := testhelper.Module[*broadcasts.Module](d.env).Schedule(ctx, d.s, scheduled, broadcasts.ScheduleInput{Revision: testhelper.BroadcastRevisionIn(ctx, d.t, d.s, scheduled), ScheduledAt: time.Now().Add(time.Hour)})
	require.NoError(t, err)
	d.env.Unscoped.Broadcast.UpdateOneID(scheduled).SetFromEmail("noreply@" + fixtures.SendingDomainUnverifiedDomain).ExecX(ctx)

	_, err = d.del.Plan(ctx, d.s, scheduled)

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.UnverifiedDomain, held.Reason)
}
