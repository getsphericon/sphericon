package connections

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// DueForQuotaRefresh returns up to limit Connections of the providers whose quota is due a read,
// the least recently read first with NULLS FIRST, so a Connection never read is reached before the
// already-read ones. Only a Connection with a kept sender is read: one account is read once however
// many senders use it. A deleted Connection is skipped (ADR 0099). The read crosses Workspaces, so it
// takes the job's raw client.
func (m *Module) DueForQuotaRefresh(ctx context.Context, client *scoped.Unscoped, limit int) ([]*ent.Connection, error) {
	periodic := m.catalog.PeriodicQuotaProviders(ctx)
	if len(periodic) == 0 {
		return nil, nil
	}
	states, err := client.ConnectionProviderState.Query().
		Where(connectionproviderstate.HasConnectionWith(
			connection.ProviderIDIn(periodic...), connection.DiscardedAtIsNil(),
			connection.HasIntegrationsWith(integration.DiscardedAtIsNil()),
		)).
		Order(
			connectionproviderstate.ByProviderQuotaCheckedAt(sql.OrderAsc(), sql.OrderNullsFirst()),
			connectionproviderstate.ByConnectionID(),
		).
		Limit(limit).
		WithConnection().
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(states, func(state *ent.ConnectionProviderState, _ int) *ent.Connection { return state.Edges.Connection }), nil
}
