package analyticsstore_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// A row Postgres deletes leaves the store's copy, whatever deleted it: the removals the core records
// with the delete are applied before the rows (ADR 0347).

// An Event deleted in Postgres, as the reach-back deletes the opens and clicks of a refused message,
// is in no answer once the watermark passes the delete.
func TestADeletedEventLeavesEveryAnswer(t *testing.T) {
	f := follow(t)
	contact := f.newContact(t, "engaged@example.com")
	kept := f.record(t, &contact)
	deleted := f.record(t, &contact)
	loaded := f.answeredAfter(t, time.Now(), at(2))
	require.Contains(t, loaded, contact)

	moment := time.Now()
	require.NoError(t, f.env.Bus.WithinScopedTx(t.Context(), f.env.DB.Scoped(fixtures.DunderID), func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the delete the store must follow
		return ts.Event().DeleteOneID(deleted).Exec(t.Context())
	}))

	once := f.answeredAfter(t, moment, at(1))
	twice := f.answeredAfter(t, moment, at(2))
	assert.Contains(t, once, contact, "the Event that stays")
	assert.NotContains(t, twice, contact, "the deleted Event is counted no more")
	_ = kept
}

// A refund dated between two others, which arrives last, restates the Movements after it: the revenue
// is the Order's once, not the old Movements' and the new ones'.
func TestAnEditedOrderIsCountedOnceAfterItsMovementsAreRestated(t *testing.T) {
	f := follow(t)
	buyer := f.newContact(t, "buyer@example.com")
	day := func(n int) time.Time { return time.Now().UTC().AddDate(0, 0, -n) }
	shop := testhelper.Module[*orders.Module](f.env)
	send := func(id, action string, total float64, n int, props map[string]any) {
		t.Helper()
		in := orders.OrderEvent{Action: action, Properties: props, ContactID: buyer, OccurredAt: day(n), EventID: id}
		require.NoError(t, shop.Prepare(t.Context(), f.env.DB.Scoped(fixtures.DunderID), in))
		require.NoError(t, f.env.Bus.WithinScopedTx(t.Context(), f.env.DB.Scoped(fixtures.DunderID), func(ts *ent.Scoped, _ events.Publisher) error {
			// test writes: Record is the operation under test: it restates the Movements
			return shop.Record(t.Context(), ts, in, nil)
		}))
	}
	props := func(total float64, refund string) map[string]any {
		p := map[string]any{"order_id": "RS-1", "total": total, "currency": "USD"}
		if refund != "" {
			p["refund_id"] = refund
		}
		return p
	}
	written := time.Now()
	send("rs-1", orders.ActionCompleted, 100, 5, props(100, ""))
	send("rs-2", orders.ActionRefunded, 10, 1, props(10, "r-late"))
	revenue := func(amount int64) []condition.SetTest {
		return []condition.SetTest{{Order: &condition.OrderSetTest{Measure: conditiontree.MeasureRevenue, Operator: conditiontree.AtLeast, Amount: amount, Currency: "USD"}}}
	}
	before := f.answeredAfter(t, written, revenue(9000))
	require.Contains(t, before, buyer)

	moment := time.Now()
	send("rs-3", orders.ActionRefunded, 10, 3, props(10, "r-early"))

	net := f.answeredAfter(t, moment, revenue(8000))
	over := f.answeredAfter(t, moment, revenue(8001))
	assert.Contains(t, net, buyer, "100 - 10 - 10")
	assert.NotContains(t, over, buyer, "no Movement is counted twice")
}
