package businesseventdeliveries_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// The processing a retry queues can start an Automation that sends, so an Agent connection without
// mcp:send does not queue it.
func TestARetryIsRefusedToAnAgentConnectionWithoutMcpSend(t *testing.T) {
	env := testhelper.Setup(t)
	deliveries := testhelper.Module[*businesseventdeliveries.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)

	_, refused := deliveries.RetryDelivery(events.SendLocked(t.Context()), s, fixtures.BusinessEventDeliveryAcmeFailedID)
	kept, err := deliveries.ReadDelivery(t.Context(), s, fixtures.BusinessEventDeliveryAcmeFailedID)
	require.NoError(t, err)

	require.ErrorIs(t, refused, businesseventdeliveries.ErrSendLocked)
	assert.Equal(t, businesseventprocessing.Failed, kept.ProcessingState)
}

// Nor does it by resuming the Connection that kept deliveries: the Connection stays paused.
func TestAResumeThatQueuesDeliveriesIsRefusedToAnAgentConnectionWithoutMcpSend(t *testing.T) {
	env := testhelper.Setup(t)
	stores := testhelper.Module[*connections.Module](env)
	s := scoped.New(env.DB, fixtures.InitechID)

	// test writes: the resume is the operation under test: it is refused before it queues a delivery.
	_, refused := stores.SetPaused(events.SendLocked(t.Context()), s, fixtures.ConnectionInitechStoreID, false)
	store, err := stores.Get(t.Context(), s, fixtures.ConnectionInitechStoreID)
	require.NoError(t, err)

	require.ErrorIs(t, refused, businesseventdeliveries.ErrSendLocked)
	assert.True(t, store.Paused)
}
