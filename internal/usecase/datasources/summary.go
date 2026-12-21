// Package datasources reads Workspace activity across configured Event source inputs and Connections.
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
	catalog     *providercatalog.Module
	inputs      *eventsources.Module
	connections *connections.Module
}

func New(catalog *providercatalog.Module, inputs *eventsources.Module, connections *connections.Module) *UseCase {
	return &UseCase{catalog: catalog, inputs: inputs, connections: connections}
}

type Summary struct {
	datasourcehealth.Totals

	ProviderID         providers.ID
	CanViewLiveEvents  bool
	ConnectionActivity []connections.ConnectionActivity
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
		available[entry.ProviderID] = entry.EventSourceAvailable()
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

	activity, err := u.connections.DataSourceActivity(ctx, s, catalog)
	if err != nil {
		return nil, err
	}
	for _, connection := range activity {
		summary := grouped[connection.ProviderID]
		summary.ProviderID = connection.ProviderID
		summary.ConnectionActivity = append(summary.ConnectionActivity, connection)
		summary.Add(connection.Enabled, connection.NeedsAttention, connection.LastActivityAt)
		grouped[connection.ProviderID] = summary
	}

	sorted := slices.Sorted(maps.Keys(grouped))
	result := make([]Summary, 0, len(sorted))
	for _, id := range sorted {
		result = append(result, grouped[id])
	}
	return result, nil
}
