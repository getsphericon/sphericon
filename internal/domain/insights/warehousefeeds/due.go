package warehousefeeds

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/warehousefeed"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
)

// Due lists, across Workspaces, the jobs of the tables whose load is due and no job holds. A suspended
// Workspace keeps its feed: it sends no message.
func (m *Module) Due(ctx context.Context, u *ent.Unscoped) ([]LoadArgs, error) {
	rows, err := u.WarehouseFeedTable.Query().
		Where(m.due(), loadable()).
		Order(ent.Asc(warehousefeedtable.FieldNextLoadAt, warehousefeedtable.FieldID)).
		Select(warehousefeedtable.FieldID, warehousefeedtable.FieldWorkspaceID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]LoadArgs, len(rows))
	for i, row := range rows {
		out[i] = loadArgs(row.WorkspaceID, row.ID)
	}
	return out, nil
}

// due is a table whose load is due, which no failure stopped and no job holds.
func (m *Module) due() predicate.WarehouseFeedTable {
	now := m.now()
	return warehousefeedtable.And(
		warehousefeedtable.NextLoadAtLTE(now), warehousefeedtable.StoppedAtIsNil(),
		warehousefeedtable.Or(warehousefeedtable.LeaseEndsAtIsNil(), warehousefeedtable.LeaseEndsAtLTE(now)),
	)
}

// loadable is a table of a live Workspace whose Connection takes calls.
func loadable() predicate.WarehouseFeedTable {
	return warehousefeedtable.HasFeedWith(warehousefeed.HasConnectionWith(
		connection.Paused(false), connection.DiscardedAtIsNil(), connection.HasWorkspaceWith(workspaces.Live()),
		connection.HasProviderStateWith(connectionproviderstate.SettingsStoppedAtIsNil(), connectionproviderstate.ProviderRefusedAtIsNil()),
	))
}
