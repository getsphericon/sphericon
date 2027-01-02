package broadcasts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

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
