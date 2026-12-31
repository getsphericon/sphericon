package workspaces

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/ent/workspacestanding"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/workspacebounds"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingdecision"
)

// The unique constraints of the Workspaces (ADR 0106): no client can break them.
var _ = db.Declare(
	db.Fault("workspaces_collect_key_key", "the collect key is drawn at random (credentials.GenerateCollectKey)"),
	db.Fault("workspace_standing_workspace_id_key", "a standing is written ON CONFLICT (workspace_id), by Module.CreateIn and the feed"),
)

// NewAttributionWindowDays is the attribution window a new Workspace starts with, and the one the
// tombstone of an erased Workspace goes back to.
const NewAttributionWindowDays = workspacebounds.NewAttributionWindowDaysDefault

// NewRequireVerifiedAddress is the verified address rule a new Workspace starts with, on (ADR 0428),
// and the one the tombstone of an erased Workspace goes back to.
const NewRequireVerifiedAddress = true

// NewWorkspace is a Workspace to write: its name, the Send cap it starts with, nil for none, and the
// Organization it belongs to (ADR 0411).
type NewWorkspace struct {
	Name           string
	SendCap        *int
	OrganizationID int64
}

// CreateIn writes the Workspace as in describes it in tx, with a fresh collect key and the Send cap it
// starts with (ADR 0067; nil for none), and its standing beside it (ADR 0168). It writes no sending rule:
// the Frequency caps and Sending windows of a Workspace with no row are the defaults of their owners
// (ADR 0134, ADR 0137: frequencycap.Default, sendingwindow.Default). Only the creation of a
// Workspace with its Owner calls it (memberships.CreateWorkspaceIn): a Workspace is reached through
// its Memberships, so one without its Owner is unreachable.
func (m *Module) CreateIn(ctx context.Context, tx *ent.Client, in NewWorkspace) (*ent.Workspace, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	if err := CheckSendCap(in.SendCap); err != nil {
		return nil, err
	}
	ws, err := tx.Workspace.Create().
		SetName(name).
		SetCollectKey(credentials.GenerateCollectKey()).
		SetRequireVerifiedAddress(NewRequireVerifiedAddress).
		SetEngagementTrackingDefault(trackingdecision.Track).
		SetAttributionWindowDays(NewAttributionWindowDays).
		SetNillableSendCap(in.SendCap).
		SetOrganizationID(in.OrganizationID).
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
	return tx.Workspace.Get(ctx, id)
}

// PlaceIn gives the Workspace id the Organization organizationID in tx, when it has none: only the
// step that places such Workspaces does (organizations.Module.PlaceWorkspaces), since the
// Organization of a Workspace never changes.
func (m *Module) PlaceIn(ctx context.Context, tx *ent.Client, id, organizationID int64) error {
	return tx.Workspace.Update().
		Where(workspace.ID(id), workspace.OrganizationIDIsNil()).
		SetOrganizationID(organizationID).
		Exec(ctx)
}
