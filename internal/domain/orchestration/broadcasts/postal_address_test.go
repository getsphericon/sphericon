package broadcasts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// Scheduling arms marketing email, whose footer carries the Workspace's postal address (ADR 0156):
// without one the email Broadcast is refused and stays a draft with no time and no job.
func TestScheduleOfAnEmailBroadcastIsRefusedWithoutAPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.PostlessID)
	m := testhelper.Module[*broadcasts.Module](env)
	revision := testhelper.BroadcastRevisionIn(t.Context(), t, s, fixtures.BroadcastPostlessDraftID)

	_, err := m.Schedule(t.Context(), s, fixtures.BroadcastPostlessDraftID, broadcasts.ScheduleInput{Revision: revision, Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})

	require.ErrorIs(t, err, outboundmessages.ErrPostalAddressRequired)
	got := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastPostlessDraftID)
	assert.Equal(t, sendstate.Draft, got.SendState)
	assert.Nil(t, got.ScheduledAt)
	queued := env.JobsOf(t, sendKind)
	assert.Empty(t, queued, "no send job is queued")
}

// Send arms the email Broadcast at once, so it is refused the same way and nothing is queued.
func TestSendOfAnEmailBroadcastIsRefusedWithoutAPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.PostlessID)
	m := testhelper.Module[*broadcasts.Module](env)
	revision := testhelper.BroadcastRevisionIn(t.Context(), t, s, fixtures.BroadcastPostlessDraftID)

	_, err := m.Send(t.Context(), s, fixtures.BroadcastPostlessDraftID, revision)

	require.ErrorIs(t, err, outboundmessages.ErrPostalAddressRequired)
	status := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastPostlessDraftID).SendState
	assert.Equal(t, sendstate.Draft, status)
	queued := env.JobsOf(t, sendKind)
	assert.Empty(t, queued, "no send job is queued")
}

// The address is the marketing email footer's: an SMS Broadcast carries none and is scheduled
// without it.
func TestScheduleOfAnSMSBroadcastNeedsNoPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.PostlessSmsID)
	m := testhelper.Module[*broadcasts.Module](env)
	revision := testhelper.BroadcastRevisionIn(t.Context(), t, s, fixtures.BroadcastPostlessSmsDraftID)

	scheduled, err := m.Schedule(t.Context(), s, fixtures.BroadcastPostlessSmsDraftID, broadcasts.ScheduleInput{Revision: revision, Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})

	require.NoError(t, err)
	assert.Equal(t, sendstate.Scheduled, scheduled.Broadcast.SendState)
}
