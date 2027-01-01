package jobs_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventreceipt"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// pruneReceipts works the periodic prune of the receipts of external facts, as river runs it.
func pruneReceipts(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	env.EnqueueJob(t, jobs.PruneReceiptsArgs{})
	env.PerformEnqueuedJobs(t, jobs.PruneReceiptsArgs{})
}

// A receipt of an external fact ends after 30 days (ADR 0215): the fixture one 31 days old is
// deleted and the one 29 days old stays.
func TestTheReceiptsJobDeletesReceiptsOlderThanThirtyDays(t *testing.T) {
	env := testhelper.Setup(t)

	pruneReceipts(t, env)

	left := env.DB.EventReceipt.Query().
		Where(eventreceipt.IDIn(fixtures.EventReceiptOldID, fixtures.EventReceiptRecentID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.EventReceiptRecentID}, left)
}

// A fact redelivered once its receipt is gone is refused by its Event, which is kept (ADR 0215):
// the redelivery runs no reaction, stores no second Event and queues no consumer.
func TestAFactRedeliveredAfterItsReceiptEndsIsADuplicateOfItsEvent(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	env.Bus.UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			fact, ok := ev.(*events.CollectedEvent)
			return ok && fact.Action == "provider.delivered"
		},
		Handle: func(ctx context.Context, s *scoped.Scoped, _ events.Envelope, _ events.DomainEvent) error {
			return env.Bus.PublishIn(ctx, s, &events.CollectedEvent{WorkspaceID: s.WorkspaceID(), Action: "provider.handled"})
		},
	})
	fact := &events.CollectedEvent{WorkspaceID: fixtures.AcmeID, Action: "provider.delivered", DedupID: "provider-delivery-1"}

	require.NoError(t, env.Bus.Publish(ctx, fact))
	claimed := env.DB.EventReceipt.Query().Order(ent.Desc(eventreceipt.FieldID)).FirstX(ctx)
	first := env.StoredEvents(t, "provider.delivered", "provider.handled")
	queued := env.QueuedEnvelopes(t, events.NameCollected)
	clock.Advance(31 * 24 * time.Hour)
	pruneReceipts(t, env)
	receiptKept := env.DB.EventReceipt.Query().Where(eventreceipt.ID(claimed.ID)).ExistX(ctx)
	require.False(t, receiptKept, "the fact's receipt is past 30 days")
	require.NoError(t, env.Bus.Publish(ctx, fact))

	after := env.StoredEvents(t, "provider.delivered", "provider.handled")
	assert.Equal(t, idsOf(first), idsOf(after), "the Event and its reaction's Event only, as first stored")
	requeued := env.QueuedEnvelopes(t, events.NameCollected)
	assert.Equal(t, queued, requeued, "no consumer is queued again")
}

// idsOf is the ids of the Events, in their order.
func idsOf(rows []*ent.Event) []int64 {
	return lo.Map(rows, func(r *ent.Event, _ int) int64 { return r.ID })
}
