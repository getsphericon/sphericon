// Package datasources reads Workspace activity across configured event feeds and store accounts.
package datasources

import (
	"context"
	"maps"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/datasourcehealth"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type UseCase struct {
	catalog *providercatalog.Module
	inputs  *eventsources.Module
	stores  *connections.Module
}

func New(catalog *providercatalog.Module, inputs *eventsources.Module, stores *connections.Module) *UseCase {
	return &UseCase{catalog: catalog, inputs: inputs, stores: stores}
}

type Summary struct {
	datasourcehealth.Totals

	ProviderID        providers.ID
	CanViewLiveEvents bool
	StoreActivity     []connections.StoreActivity
}

func (u *UseCase) List(ctx context.Context, s *ent.Scoped) ([]Summary, error) {
	catalog, err := u.catalog.Entries(ctx)
	if err != nil {
		return nil, err
	}
	inputs, err := u.inputs.List(ctx, s)
	if err != nil {
		return nil, err
	}
	stalled, err := u.inputs.Stalled(ctx, s)
	if err != nil {
		return nil, err
	}
	stalledIDs := make(map[int64]bool, len(stalled))
	for i := range stalled {
		stalledIDs[stalled[i].InputID] = true
	}

	available := make(map[providers.ID]bool, len(catalog))
	for i := range catalog {
		entry := &catalog[i]
		available[entry.ProviderID] = entry.EventSourceAvailable
	}
	grouped := make(map[providers.ID]Summary)
	for i := range inputs {
		input := &inputs[i]
		if input.ArchivedAt != nil {
			continue
		}
		id := providers.ID(input.Platform)
		summary := grouped[id]
		summary.ProviderID = id
		summary.CanViewLiveEvents = true
		summary.Add(input.Enabled, !available[id] || input.KeyPrefix == nil || stalledIDs[input.InputID], input.LastDeliveredAt)
		grouped[id] = summary
	}

	stores, err := u.stores.DataSourceActivity(ctx, s, catalog)
	if err != nil {
		return nil, err
	}
	for _, store := range stores {
		summary := grouped[store.ProviderID]
		summary.ProviderID = store.ProviderID
		summary.StoreActivity = append(summary.StoreActivity, store)
		summary.Add(store.Enabled, store.NeedsAttention, store.LastActivityAt)
		grouped[store.ProviderID] = summary
	}

	sorted := slices.Sorted(maps.Keys(grouped))
	result := make([]Summary, 0, len(sorted))
	for _, id := range sorted {
		result = append(result, grouped[id])
	}
	return result, nil
}
