package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// Deleting a store Connection settles the order it kept: the one whose job is still queued ends once,
// discarded and without the customer, and no Order is recorded and no Automation starts.
func TestSiteDeletingAStoreConnectionDiscardsTheOrdersItKept(t *testing.T) {
	for name, store := range map[string]storeRow{
		"paused": pausedStore, "with the job still queued": listeningStore,
	} {
		t.Run(name, func(t *testing.T) {
			s := newLiveStore(t, "embedded", store)
			s.sells(t, "42", "19.00", "USD", fixtures.ContactStorefrontDanEmail)
			// A store with a live subscription cannot be deleted.
			s.release(t)
			owner := s.env.SiteActor(t, s.owner)
			params := siteapi.SiteConnectionsDeleteParams{WorkspaceID: eid(s.workspace), ConnectionID: eid(s.account)}
			recorded := storedEventIDs(s.env.StoredEvents(t, orders.ActionCompleted))

			err := owner.SiteConnectionsDelete(t.Context(), params)

			require.NoError(t, err)
			s.work(t)
			states, kept := s.states(t), s.kept(t)
			assert.Equal(t, []businesseventprocessing.State{businesseventprocessing.Discarded}, states)
			assert.Empty(t, lo.FlatMap(kept, func(d *ent.BusinessEventDelivery, _ int) []string { return d.PersonDigests }))
			assert.Empty(t, lo.FlatMap(kept, func(d *ent.BusinessEventDelivery, _ int) []byte { return d.NormalizedDelivery }))
			after := storedEventIDs(s.env.StoredEvents(t, orders.ActionCompleted))
			assert.Equal(t, recorded, after, "no Order, and nothing for an Automation to start on")
		})
	}
}

func storedEventIDs(stored []*ent.Event) []int64 {
	return lo.Map(stored, func(event *ent.Event, _ int) int64 { return event.ID })
}
