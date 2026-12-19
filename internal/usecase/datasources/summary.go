// Package datasources reads Workspace activity across configured event feeds and store accounts.
package datasources

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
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
	ProviderID        providers.ID
	ConnectionCount   int32
	EnabledCount      int32
	AttentionCount    int32
	Disabled          bool
	LastActivityAt    *time.Time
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
	quiet, err := u.inputs.Quiet(ctx, s)
	if err != nil {
		return nil, err
	}
	quietIDs := make(map[int64]bool, len(quiet))
	for _, input := range quiet {
		quietIDs[input.InputID] = true
	}

	available := make(map[providers.ID]bool, len(catalog))
	for _, entry := range catalog {
		available[entry.ProviderID] = entry.EventSourceAvailable
	}
	grouped := make(map[providers.ID]Summary)
	for _, input := range inputs {
		if input.ArchivedAt != nil {
			continue
		}
		id := providers.ID(input.Platform)
		summary := grouped[id]
		summary.ProviderID = id
		summary.CanViewLiveEvents = true
		summary.add(input.Enabled, !available[id] || input.KeyPrefix == nil || quietIDs[input.InputID], input.LastDeliveredAt)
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
		summary.add(store.Enabled, store.NeedsAttention, store.LastActivityAt)
		grouped[store.ProviderID] = summary
	}

	sorted := slices.Sorted(maps.Keys(grouped))
	result := make([]Summary, 0, len(sorted))
	for _, id := range sorted {
		summary := grouped[id]
		summary.Disabled = summary.EnabledCount == 0
		result = append(result, summary)
	}
	return result, nil
}

func (s *Summary) add(enabled, needsAttention bool, activity *time.Time) {
	s.ConnectionCount++
	if enabled {
		s.EnabledCount++
		if needsAttention {
			s.AttentionCount++
		}
	}
	if activity != nil && (s.LastActivityAt == nil || activity.After(*s.LastActivityAt)) {
		s.LastActivityAt = activity
	}
}
