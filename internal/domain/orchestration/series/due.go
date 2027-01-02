package series

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastseries"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// Due returns the active, kept series across Workspaces, each with its id and its Workspace: the
// scheduler's tick queues one job for each. It reads with the raw client, as no Workspace scope covers
// every Workspace (docs/architecture/workspace-scoping.md).
func (*Module) Due(ctx context.Context, client *scoped.Unscoped) ([]*ent.BroadcastSeries, error) {
	return client.BroadcastSeries.Query().
		Where(broadcastseries.ActivityStateEQ(definitionstate.ActivityStateActive), broadcastseries.ArchivedAtIsNil()).
		Select(broadcastseries.FieldID, broadcastseries.FieldWorkspaceID).
		Order(ent.Asc(broadcastseries.FieldID)).
		All(ctx)
}
