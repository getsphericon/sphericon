package events_test

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Retries of one clientEventId that arrive at the same moment, each published in a transaction
// of its own on a connection of its own, are one Event, stored and published once: the unique
// source_id is the gate, and the transactions that lose the race publish nothing.
func TestPublishingOneClientEventIdConcurrentlyStoresAndPublishesItOnce(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	client, bus := env.DB, env.Bus
	const action = "race_client_event"

	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Go(func() {
			errs[i] = bus.WithinTx(t.Context(), func(_ *ent.Client, pub events.Publisher) error {
				return pub.Publish(t.Context(), &events.CollectedEvent{
					WorkspaceID: fixtures.AcmeID, VisitorID: "v-race", Action: action,
					DedupID: "collect:race:evt-1",
				})
			})
		})
	}
	wg.Wait()

	for _, err := range errs {
		require.NoError(t, err)
	}
	stored, err := testhelper.UnscopedOf(client).Event.Query().Where(event.WorkspaceID(fixtures.AcmeID), event.Action(action)).Only(t.Context())
	require.NoError(t, err)
	require.NotNil(t, stored.SourceID)
	assert.Equal(t, events.NameCollected+":collect:race:evt-1", *stored.SourceID)
	published := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	assert.Equal(t, []*events.CollectedEvent{{WorkspaceID: fixtures.AcmeID, VisitorID: "v-race", Action: action, DedupID: "collect:race:evt-1"}}, published)
}
