package workspaces

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/ent/workspacestanding"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// attributionWindowDays is the Attribution window of a new Workspace until it sets one: 5 days
// (ADR 0064).
const attributionWindowDays = 5

// The unique constraints of the Workspaces (ADR 0106): no client can break them.
var _ = db.Declare(
	db.Fault("workspaces_collect_key_key", "the collect key is drawn at random (credentials.GenerateCollectKey)"),
	db.Fault("workspace_standing_workspace_id_key", "a standing is written ON CONFLICT (workspace_id), by Module.CreateIn and the feed"),
)

// CreateIn writes a new Workspace named name in tx, with a fresh collect key and the Send cap it
// starts with (ADR 0067; nil for none), its standing beside it (ADR 0168) and the sending rules it
// starts with (ADR 0134, ADR 0137: the SMS Frequency cap and Sending window). Only the creation of a
// Workspace with its Owner calls it (memberships.CreateWorkspaceIn): a Workspace is reached through
// its Memberships, so one without its Owner is unreachable.
func (m *Module) CreateIn(ctx context.Context, tx *ent.Client, name string, sendCap *int) (*ent.Workspace, error) {
	name, err := validation.Name(name)
	if err != nil {
		return nil, err
	}
	if err := CheckSendCap(sendCap); err != nil {
		return nil, err
	}
	ws, err := tx.Workspace.Create().
		SetName(name).
		SetCollectKey(credentials.GenerateCollectKey()).
		SetEngagementTrackingDefault(workspace.EngagementTrackingDefaultTrack).
		SetAttributionWindowDays(attributionWindowDays).
		SetNillableSendCap(sendCap).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	id := ws.ID
	// What the service keeps about it for itself lives beside it (ADR 0168); the feed's hook may
	// have made it already, with the Workspace's first feed position.
	err = tx.WorkspaceStanding.Create().SetWorkspaceID(id).
		OnConflictColumns(workspacestanding.FieldWorkspaceID).DoNothing().Exec(ctx)
	if _, err := db.Inserted(err); err != nil {
		return nil, err
	}
	if err := writeStartingRulesIn(ctx, tx.Scoped(id)); err != nil {
		return nil, err
	}
	return tx.Workspace.Get(ctx, id)
}
