package connections_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

func keptDelivery(t *testing.T, env *testhelper.TestEnv, workspaceID, id int64) *ent.BusinessEventDelivery {
	t.Helper()
	delivery, err := scoped.New(env.DB, workspaceID).BusinessEventDelivery().Get(t.Context(), id)
	require.NoError(t, err)
	return delivery
}

// A deleted Connection will never be resumed and no Member can reach its deliveries, so the deletion
// ends the waiting and the failed ones as discarded, without their order and whom they name.
func TestDeletingAConnectionDiscardsItsWaitingAndFailedDeliveries(t *testing.T) {
	env := testhelper.Setup(t)
	stores := testhelper.Module[*connections.Module](env)

	require.NoError(t, stores.Delete(t.Context(), scoped.New(env.DB, fixtures.InitechID), fixtures.ConnectionInitechFormerStoreID))

	for id, outcomes := range map[int64][]businesseventprocessing.OperationOutcome{
		fixtures.BusinessEventDeliveryFormerWaitingID: {businesseventprocessing.OperationDiscarded},
		fixtures.BusinessEventDeliveryFormerFailedID: {
			businesseventprocessing.OperationAccepted, businesseventprocessing.OperationDiscarded, businesseventprocessing.OperationDiscarded,
		},
	} {
		delivery := keptDelivery(t, env, fixtures.InitechID, id)
		assert.Equal(t, businesseventprocessing.Discarded, delivery.ProcessingState)
		assert.Empty(t, delivery.NormalizedDelivery)
		assert.Empty(t, delivery.PersonDigests)
		assert.NotNil(t, delivery.SettledAt)
		settled := outcomesOf(delivery)
		assert.Equal(t, outcomes, settled)
	}
}

func outcomesOf(delivery *ent.BusinessEventDelivery) []businesseventprocessing.OperationOutcome {
	return lo.Map(delivery.Operations, func(o businesseventprocessing.Operation, _ int) businesseventprocessing.OperationOutcome {
		return o.Outcome
	})
}

// A delivery whose job settled it before the deletion keeps the outcome and the moment it has.
func TestDeletingAConnectionLeavesItsSettledDeliveries(t *testing.T) {
	env := testhelper.Setup(t)
	stores := testhelper.Module[*connections.Module](env)
	before := keptDelivery(t, env, fixtures.InitechID, fixtures.BusinessEventDeliveryFormerAppliedID)

	require.NoError(t, stores.Delete(t.Context(), scoped.New(env.DB, fixtures.InitechID), fixtures.ConnectionInitechFormerStoreID))

	delivery := keptDelivery(t, env, fixtures.InitechID, fixtures.BusinessEventDeliveryFormerAppliedID)
	assert.Equal(t, businesseventprocessing.Applied, delivery.ProcessingState)
	assert.Equal(t, before.SettledAt, delivery.SettledAt)
}

// A Notification reference not resolved yet has no operation: it goes with the facts it was sent with.
func TestDeletingAConnectionDiscardsItsUnresolvedReferences(t *testing.T) {
	env := testhelper.Setup(t)
	stores := testhelper.Module[*connections.Module](env)

	require.NoError(t, stores.Delete(t.Context(), scoped.New(env.DB, fixtures.InitechID), fixtures.ConnectionInitechFormerStoreID))

	delivery := keptDelivery(t, env, fixtures.InitechID, fixtures.BusinessEventDeliveryFormerReferenceID)
	assert.Equal(t, businesseventprocessing.Discarded, delivery.ProcessingState)
	assert.Empty(t, delivery.NotificationFactsEncrypted)
	assert.Empty(t, delivery.Operations)
}

// A Conflict nobody acknowledged is settled by the deletion, with nobody named as having acknowledged it.
func TestDeletingAConnectionSettlesItsUnacknowledgedConflicts(t *testing.T) {
	env := testhelper.Setup(t)
	stores := testhelper.Module[*connections.Module](env)

	require.NoError(t, stores.Delete(t.Context(), scoped.New(env.DB, fixtures.InitechID), fixtures.ConnectionInitechFormerStoreID))

	delivery := keptDelivery(t, env, fixtures.InitechID, fixtures.BusinessEventDeliveryFormerConflictID)
	assert.Equal(t, businesseventprocessing.Conflict, delivery.ProcessingState)
	assert.NotNil(t, delivery.ConflictAcknowledgedAt)
	assert.Nil(t, delivery.ConflictAcknowledgedBy)
	assert.NotNil(t, delivery.SettledAt)
}

// What the deletion settled ends as any settled delivery does, 30 days later.
func TestTheSweepEndsTheDeliveriesOfADeletedConnection(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	stores := testhelper.Module[*connections.Module](env)
	s := scoped.New(env.DB, fixtures.InitechID)
	ids := []int64{
		fixtures.BusinessEventDeliveryFormerWaitingID, fixtures.BusinessEventDeliveryFormerFailedID, fixtures.BusinessEventDeliveryFormerConflictID,
	}
	// test writes: what the sweep ends after a deletion is under test, the deletion included.
	require.NoError(t, stores.Delete(t.Context(), s, fixtures.ConnectionInitechFormerStoreID))
	sweep := func() []int64 {
		env.EnqueueJob(t, jobs.PruneBusinessEventDeliveriesArgs{})
		env.PerformEnqueuedJobs(t, jobs.PruneBusinessEventDeliveriesArgs{})
		kept, err := s.BusinessEventDelivery().Query().Where(businesseventdelivery.IDIn(ids...)).
			Order(ent.Asc(businesseventdelivery.FieldID)).IDs(t.Context())
		require.NoError(t, err)
		return kept
	}

	clock.Advance(29 * 24 * time.Hour)
	before := sweep()
	clock.Advance(2 * 24 * time.Hour)
	after := sweep()

	assert.Equal(t, ids, before)
	assert.Empty(t, after)
}

// A refused deletion, of a Connection still in use or of another Workspace's, changes no delivery.
func TestARefusedDeletionOfAConnectionKeepsItsDeliveries(t *testing.T) {
	env := testhelper.Setup(t)
	stores := testhelper.Module[*connections.Module](env)

	// test writes: the refused deletion is the operation under test.
	inUse := stores.Delete(t.Context(), scoped.New(env.DB, fixtures.InitechID), fixtures.ConnectionInitechStoreID)
	foreign := stores.Delete(t.Context(), scoped.New(env.DB, fixtures.GlobexID), fixtures.ConnectionInitechFormerStoreID)

	require.ErrorContains(t, inUse, "connection in use")
	require.ErrorIs(t, foreign, connections.ErrNotFound)
	for id, state := range map[int64]businesseventprocessing.State{
		fixtures.BusinessEventDeliveryErasableWaitingID: businesseventprocessing.Pending,
		fixtures.BusinessEventDeliveryErasableFailedID:  businesseventprocessing.Failed,
		fixtures.BusinessEventDeliveryFormerWaitingID:   businesseventprocessing.Pending,
		fixtures.BusinessEventDeliveryFormerFailedID:    businesseventprocessing.Failed,
	} {
		delivery := keptDelivery(t, env, fixtures.InitechID, id)
		assert.Equal(t, state, delivery.ProcessingState)
		assert.NotEmpty(t, delivery.NormalizedDelivery)
	}
	conflict := keptDelivery(t, env, fixtures.InitechID, fixtures.BusinessEventDeliveryFormerConflictID)
	assert.Nil(t, conflict.SettledAt)
}
