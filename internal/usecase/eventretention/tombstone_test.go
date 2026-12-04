package eventretention_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/withdrawaltombstone"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/messageretention"
	"github.com/getsphericon/sphericon/internal/usecase/orderrecording"
	"github.com/getsphericon/sphericon/internal/usecase/trackingwithdrawal"
)

// A withdrawn message's tombstone (ADR 0120) outlives the message, which message retention deletes
// (ADR 0143), so the click Event still kept of it credits no Order; it ends with Event retention
// (ADR 0019), by the same cutoff as the Events that could name it.

const day = 24 * time.Hour

// emporiumClicksRevenue is what the Emporium clicks Automation earned, as its report on /api shows.
func emporiumClicksRevenue(t *testing.T, env *testhelper.TestEnv) int64 {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.EmporiumID, apitokens.ScopeAutomationsRead))
	report, err := c.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{ID: externalapi.EntityId(fixtures.AutomationEmporiumClicksID)})
	require.NoError(t, err)
	return report.Revenue.Amount
}

// orderOfLaterWins records an Order Completed of 20.00 USD at the moment at by the Contact who
// clicked the Automation's email and, later, the Broadcast's, as the orders subscriber hands it over.
func orderOfLaterWins(t *testing.T, env *testhelper.TestEnv, id string, at time.Time) {
	t.Helper()
	s := env.DB.Scoped(fixtures.EmporiumID)
	ev := events.OrderEvent{
		Action:     orders.ActionCompleted,
		Properties: map[string]any{"order_id": id, "total": 20.0, "currency": "USD"},
		ContactID:  fixtures.ContactClickerLaterWinsID, OccurredAt: at, EventID: "completed-" + id,
	}
	recording := testhelper.Module[*orderrecording.UseCase](env)
	require.NoError(t, recording.Prepare(t.Context(), s, ev))
	require.NoError(t, recording.Record(t.Context(), s, ev))
}

func TestAWithdrawnMessagesTombstoneOutlivesItAndEndsWithEventRetention(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := setupRetaining(t, day, testhelper.WithClock(clock.Now))
	s := env.DB.Scoped(fixtures.EmporiumID)
	// The default withdraws the later Broadcast email, whose click is the Contact's latest.
	_, err := testhelper.Module[*trackingwithdrawal.UseCase](env).WithdrawUngranted(t.Context(), s, trackingwithdrawal.Ungranted{
		Before: env.FixturesNow(), After: fixtures.OutboundEmporiumLaterWinsID - 1, Limit: 1, Batches: 1,
	})
	require.NoError(t, err)
	messages := messageretention.New(env.DB, env.Bus, testhelper.Module[*broadcasts.Module](env), day,
		drain.Size, func() time.Time { return time.Now().Add(1000 * day) })
	gone, err := messages.Prune(t.Context(), fixtures.EmporiumID, messageretention.Budget)
	require.NoError(t, err)
	require.NotZero(t, gone.Broadcast, "the withdrawn email is gone")
	before := emporiumClicksRevenue(t, env)
	orderOfLaterWins(t, env, "after-the-prune", clock.Now())
	earned := emporiumClicksRevenue(t, env) - before

	// The fixtures' tombstones are two days old; the one kept now is younger than the window.
	older := pruneEvents(t, env)
	afterOlder := tombstonedMessages(t, env)
	clock.Advance(2 * day)
	kept := pruneEvents(t, env)
	afterKept := tombstonedMessages(t, env)

	assert.EqualValues(t, 2, older.Tombstones, "the fixtures' tombstones end with the Events of their age")
	assert.Equal(t, []int64{fixtures.OutboundEmporiumLaterWinsID}, afterOlder, "the withdrawn email's tombstone is younger than the window")
	assert.EqualValues(t, 2000, earned, "the withdrawn email's kept click credits nothing: the Automation's earlier click does")
	assert.EqualValues(t, 1, kept.Tombstones)
	assert.Empty(t, afterKept, "the withdrawn email's tombstone ends with Event retention")
}

// tombstonedMessages is the Outbound message of every withdrawal tombstone still stored.
func tombstonedMessages(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	tombstones := env.DB.WithdrawalTombstone.Query().Order(withdrawaltombstone.ByID()).AllX(t.Context())
	return lo.Map(tombstones, func(w *ent.WithdrawalTombstone, _ int) int64 { return w.OutboundMessageID })
}
