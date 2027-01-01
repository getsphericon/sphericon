package broadcasts_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// afterRead runs act once, right after the nth read the client makes through the interceptor.
func afterRead(nth int, act func()) ent.Interceptor {
	reads := 0
	return ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			v, err := next.Query(ctx, q)
			reads++
			if reads == nth {
				act()
			}
			return v, err
		})
	})
}

// The last two sends of a Split test with no rest settle it at once: the other send is decided after
// the first, or after the second, of the reads this one's finalizer makes of what is pending. Whichever
// finalizer moves the Broadcast to sent, its window's end is stored and its pick queued.
func TestTheLastTwoSendsOfASplitTestAlwaysLeaveItsWindow(t *testing.T) {
	for _, nth := range []int{1, 2} {
		t.Run(fmt.Sprintf("decided after read %d", nth), func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)
			ctx := t.Context()
			mod := testhelper.Module[*broadcasts.Module](env)
			s := scoped.New(env.DB, fixtures.DuetID)
			now := env.FixturesNow()
			env.Unscoped.BroadcastRecipient.Intercept(afterRead(nth, func() {
				// test writes: the other send, decided between two reads of this finalizer
				env.Unscoped.OutboundMessage.UpdateOneID(fixtures.OutboundMessageDuetLastSendGoingID).
					SetDeliveryState(deliverystate.Sent).SetSentAt(now).ExecX(ctx)
			}))

			require.NoError(t, mod.Finalize(ctx, s, fixtures.BroadcastDuetLastSendID))
			require.NoError(t, mod.Finalize(ctx, s, fixtures.BroadcastDuetLastSendID), "the other send's own")

			got := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDuetLastSendID)
			picks := env.JobSchedules(t, broadcasts.PickWinnerArgs{}.Kind())
			assert.Equal(t, sendstate.Sent, got.SendState)
			require.NotNil(t, got.TestEndsAt)
			assert.WithinDuration(t, now.Add(4*time.Hour), *got.TestEndsAt, time.Second)
			assert.Equal(t, []int64{got.TestEndsAt.Unix()}, lo.Map(picks, func(at time.Time, _ int) int64 { return at.Unix() }), "one pick, at the window's end")
		})
	}
}

// A Split test with nobody to send to is sent at once, and its window ends as any other's.
func TestASplitTestToNobodyIsSentWithItsWindow(t *testing.T) {
	d := newDeliveryOf(t, time.Now, fixtures.DuetID, fixtures.BroadcastDuetNobodyID)

	_, err := d.run(fixtures.BroadcastDuetNobodyID)
	require.NoError(t, err)

	got := d.broadcastRow()
	assert.Equal(t, sendstate.Sent, got.SendState)
	assert.NotNil(t, got.TestEndsAt)
}
