// Package datasources reads the activity of the outside services a Workspace uses for anything but
// sending (ADR 0422), across their Event source inputs and Connections.
package datasources

import (
	"context"
	"maps"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/datasourcehealth"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type UseCase struct {
	catalog     *providercatalog.Module
	inputs      *eventsources.Module
	connections *connections.Module
	feeds       *warehousefeeds.Module
}

func New(catalog *providercatalog.Module, inputs *eventsources.Module, accounts *connections.Module, feeds *warehousefeeds.Module) *UseCase {
	return &UseCase{catalog: catalog, inputs: inputs, connections: accounts, feeds: feeds}
}

type Summary struct {
	datasourcehealth.Totals

	ProviderID         providers.ID
	CanViewLiveEvents  bool
	ConnectionActivity []connections.ConnectionActivity
}

// List is a Summary of each service in use that does not send, in the order of the Providers' ids.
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
	stalledIDs := lo.SliceToMap(stalled, func(in eventsources.InputView) (int64, bool) { return in.InputID, true })
	entries := lo.KeyBy(catalog, func(e providercatalog.Entry) providers.ID { return e.ProviderID })
	grouped := make(map[providers.ID]Summary)
	for i := range inputs {
		input := &inputs[i]
		id := providers.ID(input.Platform)
		entry := entries[id] // The zero Entry of a Provider the catalog no longer lists sends nothing.
		if input.ArchivedAt != nil || entry.Sends {
			continue
		}
		summary := grouped[id]
		summary.ProviderID = id
		summary.CanViewLiveEvents = true
		// Only an input that is on can need attention.
		summary.Add(input.Enabled, input.Enabled && (!entry.EventSourceAvailable() || input.KeyPrefix == nil || stalledIDs[input.InputID]), input.LastDeliveredAt)
		grouped[id] = summary
	}

	activity, err := u.connections.ServiceActivity(ctx, s, catalog)
	if err != nil {
		return nil, err
	}
	loads, err := u.feeds.LastLoads(ctx, s)
	if err != nil {
		return nil, err
	}
	failing, err := u.feeds.ListFailing(ctx, s)
	if err != nil {
		return nil, err
	}
	failingIDs := lo.SliceToMap(failing, func(f warehousefeeds.Failing) (int64, bool) { return f.ConnectionID, true })
	for _, connection := range activity {
		connection.NeedsAttention = connection.NeedsAttention || failingIDs[connection.ConnectionID]
		connection.LastActivityAt = datasourcehealth.LastActivity(connection.LastActivityAt, loads[connection.ConnectionID])
		summary := grouped[connection.ProviderID]
		summary.ProviderID = connection.ProviderID
		summary.ConnectionActivity = append(summary.ConnectionActivity, connection)
		summary.Add(connection.Enabled, connection.NeedsAttention, connection.LastActivityAt)
		if connection.NeedsSetup {
			summary.NeedsSetupCount++
		}
		grouped[connection.ProviderID] = summary
	}

	return lo.Map(slices.Sorted(maps.Keys(grouped)), func(id providers.ID, _ int) Summary { return grouped[id] }), nil
}
