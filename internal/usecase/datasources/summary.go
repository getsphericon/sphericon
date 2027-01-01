// Package datasources reads the activity of the outside services a Workspace uses for anything but
// sending (ADR 0422), across their Event source inputs and Connections.
package datasources

import (
	"context"
	"maps"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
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
	adSpend     *adspendreadings.Module
}

// Deps are the modules the use case reads.
type Deps struct {
	Catalog     *providercatalog.Module
	Inputs      *eventsources.Module
	Connections *connections.Module
	Feeds       *warehousefeeds.Module
	AdSpend     *adspendreadings.Module
}

func New(deps Deps) *UseCase {
	return &UseCase{catalog: deps.Catalog, inputs: deps.Inputs, connections: deps.Connections, feeds: deps.Feeds, adSpend: deps.AdSpend}
}

// Use is something the Workspace does with a service.
type Use string

const (
	// UseImports: an import of the service was started.
	UseImports Use = "imports"
	// UseEvents: an Event source input is on, or a Connection's reception is set up or has a topic subscription.
	UseEvents Use = "events"
	// UseAdAudiences: an Ad audience is not turned off.
	UseAdAudiences Use = "adAudiences"
	// UseWarehouseFeed: a Warehouse feed exists.
	UseWarehouseFeed Use = "warehouseFeed"
	// UseAdSpend: a Connection reads its ad spend.
	UseAdSpend Use = "adSpend"
)

type Summary struct {
	datasourcehealth.Totals

	ProviderID        providers.ID
	CanViewLiveEvents bool
	// Uses are those that are on, in the order of the constants.
	Uses               []Use
	ConnectionActivity []connections.ConnectionActivity
}

// List is a Summary of each service in use that does not send, in the order of the Providers' ids.
func (u *UseCase) List(ctx context.Context, s *scoped.Scoped) ([]Summary, error) {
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
	on := make(map[providers.ID]map[Use]bool)
	turnOn := func(id providers.ID, use Use, is bool) {
		if on[id] == nil {
			on[id] = make(map[Use]bool)
		}
		on[id][use] = on[id][use] || is
	}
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
		turnOn(id, UseEvents, input.Enabled)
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
	feeds, err := u.feeds.Connections(ctx, s)
	if err != nil {
		return nil, err
	}
	reads, err := u.adSpend.LastReads(ctx, s)
	if err != nil {
		return nil, err
	}
	troubled, err := u.adSpend.ListTroubled(ctx, s)
	if err != nil {
		return nil, err
	}
	for _, reading := range troubled {
		failingIDs[reading.ConnectionID] = true
	}
	for _, connection := range activity {
		turnOn(connection.ProviderID, UseImports, connection.Imports)
		turnOn(connection.ProviderID, UseEvents, connection.Events)
		turnOn(connection.ProviderID, UseAdAudiences, connection.AdAudiences)
		turnOn(connection.ProviderID, UseWarehouseFeed, feeds[connection.ConnectionID])
		turnOn(connection.ProviderID, UseAdSpend, lo.HasKey(reads, connection.ConnectionID))
		connection.NeedsAttention = connection.NeedsAttention || failingIDs[connection.ConnectionID]
		connection.LastActivityAt = datasourcehealth.LastActivity(connection.LastActivityAt, loads[connection.ConnectionID])
		connection.LastActivityAt = datasourcehealth.LastActivity(connection.LastActivityAt, reads[connection.ConnectionID])
		summary := grouped[connection.ProviderID]
		summary.ProviderID = connection.ProviderID
		summary.ConnectionActivity = append(summary.ConnectionActivity, connection)
		summary.Add(connection.Enabled, connection.NeedsAttention, connection.LastActivityAt)
		if connection.NeedsSetup {
			summary.NeedsSetupCount++
		}
		grouped[connection.ProviderID] = summary
	}

	order := []Use{UseImports, UseEvents, UseAdAudiences, UseWarehouseFeed, UseAdSpend}
	return lo.Map(slices.Sorted(maps.Keys(grouped)), func(id providers.ID, _ int) Summary {
		summary := grouped[id]
		summary.Uses = lo.Filter(order, func(use Use, _ int) bool { return on[id][use] })
		return summary
	}), nil
}
