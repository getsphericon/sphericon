package eventrecording_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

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
		err := env.Bus.WithinScopedTx(t.Context(), scoped.New(env.DB, fixtures.AcmeID), func(ts *scoped.Scoped) error {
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
