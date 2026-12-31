package eventrecording_test

import (
	"strconv"
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

// Workers that tell the winning and the leaving of one deal at once leave one Order, cancelled once.
func TestWorkersThatTellOfOneDealAtOnceMakeOneOrder(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	recording := newModule(env)
	s := env.DB.Scoped(fixtures.AcmeID)
	won := testNow.Add(-time.Hour)
	deals := &eventrecording.DealOrders{Origin: orderorigin.Origin{System: testhelper.DealCRMID, Store: "raced"}, Since: won}
	reports := []*v1.EventSourceResult{
		testhelper.DealWon("deal", fixtures.ContactAliceEmail, won, "10", "USD"), testhelper.DealLeftWon("deal", "", won.Add(time.Minute)),
		testhelper.DealWon("deal", fixtures.ContactAliceEmail, won, "10", "USD"), testhelper.DealLeftWon("deal", "", won.Add(time.Minute)),
	}
	workers := lo.Map(reports, func(report *v1.EventSourceResult, i int) testhelper.Writer {
		name := "worker-" + strconv.Itoa(i)
		return testhelper.Writer{Name: name, Run: func() error {
			return env.Bus.WithinScopedTx(t.Context(), s, func(ts *ent.Scoped) error {
				// test writes: a report of the deal that races with the others.
				_, err := recording.RecordBusinessEventIn(t.Context(), ts, eventrecording.BusinessEvent{
					ConnectionID: 1, DeliveryKey: name, Operation: report, ReceivedAt: testNow, Deals: deals,
				})
				return err
			})
		}}
	})
	for name, err := range env.QueueBehindKey(t, orders.LockKey(s.WorkspaceID()), workers...) {
		require.NoError(t, err, name)
	}
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	made, err := s.Order().Query().Where(order.OrderIDHasPrefix("deal:")).WithMovements().Only(t.Context())
	require.NoError(t, err)
	kinds := lo.CountValuesBy(made.Edges.Movements, func(row *ent.OrderMovement) orderfactkind.Kind { return row.Kind })
	assert.Equal(t, map[orderfactkind.Kind]int{orderfactkind.Completed: 1, orderfactkind.Cancelled: 1}, kinds)
}

// An import counts a correction of the amount as a change, and the same report again as none.
func TestACorrectedDealIsAChange(t *testing.T) {
	env := testhelper.Setup(t)
	recording := newModule(env)
	won := testNow.Add(-time.Hour)
	deals := &eventrecording.DealOrders{Origin: orderorigin.Origin{System: testhelper.DealCRMID, Store: "corrected"}, Since: won}
	var changes []bool
	for minute, amount := range []string{"10", "12", "12"} {
		report := testhelper.DealWon("deal", fixtures.ContactAliceEmail, won, amount, "USD")
		report.PropertiesAsOf = timestamppb.New(won.Add(time.Duration(minute) * time.Minute))
		item := eventrecording.SyncedEvent{Track: report, LiveSince: &won, Deals: deals}
		// test writes: a read tells of the deal.
		err := env.Bus.WithinScopedTx(t.Context(), env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped) error {
			if err := recording.LockDealsIn(t.Context(), ts, []eventrecording.SyncedEvent{item}); err != nil {
				return err
			}
			changed, err := recording.RecordSyncedDeal(t.Context(), ts, item)
			changes = append(changes, changed)
			return err
		})
		require.NoError(t, err)
	}
	assert.Equal(t, []bool{true, true, false}, changes)
}
