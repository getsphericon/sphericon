package instancestates

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/instancestate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/instance/instanceauditentries"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var _ = db.Declare(db.Fault("instance_state_workspaces_activity_workspace", "the setting selects only a live Workspace held through the change's transaction"))

var errActivityWorkspaceNotFound = validation.NotFound("instance: activity destination is not a live workspace", i18n.ErrorsWorkspaceNotFound)

// Activity owns the Instance activity destination.
type Activity struct {
	ent   *scoped.Unscoped
	now   func() time.Time
	audit *instanceauditentries.Log
}

// NewActivity builds the Instance activity destination operations.
func NewActivity(unscoped *scoped.Unscoped, now func() time.Time, audit *instanceauditentries.Log) *Activity {
	return &Activity{ent: unscoped, now: now, audit: audit}
}

// ClearActivityDestinationOfIn clears the selection when it is the Workspace id, which a deletion
// of it holds against a concurrent selection of the same Workspace, and records the change in the
// Instance audit log with no Staff member: the Instance made it (ADR 0231). Collection stops;
// Events already recorded stay in the Workspace.
func (m *Activity) ClearActivityDestinationOfIn(ctx context.Context, tx *ent.Client, id int64) error {
	before, err := tx.InstanceState.Query().Where(instancestate.ID(stateID)).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if before.ActivityWorkspaceID == nil || *before.ActivityWorkspaceID != id {
		return nil
	}
	return m.writeActivityDestinationIn(ctx, tx, before.ActivityWorkspaceID, nil, 0)
}

// HoldActivityDestinationIn holds the selection stable through the handling of a fact, which a
// change of the selection waits for.
func (*Activity) HoldActivityDestinationIn(ctx context.Context, tx *ent.Client) (*int64, error) {
	row, err := tx.InstanceState.Query().Where(instancestate.ID(stateID)).ForShare().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return row.ActivityWorkspaceID, nil
}

// ActivityDestination reads the Workspace selected to receive new Instance activity.
func (m *Activity) ActivityDestination(ctx context.Context) (*ent.Workspace, error) {
	row, err := m.ent.InstanceState.Query().Where(instancestate.ID(stateID)).
		QueryActivityWorkspace().Where(workspaces.Live()).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return row, err
}

// ActivityWorkspaces finds up to 25 live Workspaces by name or exact id for the Staff picker.
func (m *Activity) ActivityWorkspaces(ctx context.Context, search string) ([]*ent.Workspace, error) {
	q := m.ent.Workspace.Query().Where(workspaces.Live()).Order(ent.Asc(workspace.FieldName), ent.Asc(workspace.FieldID))
	search = strings.TrimSpace(search)
	if search != "" {
		q.Where(workspaces.NameOrID(search))
	}
	return q.Limit(25).All(ctx)
}

// SetActivityDestination selects or clears the Workspace that receives new Instance activity.
// The setting and its Staff audit entry commit together, and repeat choices change nothing.
func (m *Activity) SetActivityDestination(ctx context.Context, session *staffmembers.AuthenticatedSession, id *int64) error {
	if err := session.RequireRecentTOTP(m.now()); err != nil {
		return err
	}
	tx, err := m.ent.Tx(ctx)
	if err != nil {
		return fmt.Errorf("set Instance activity destination: %w", err)
	}
	if err := m.setActivityDestinationIn(ctx, tx.Client(), session, id); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

func (m *Activity) setActivityDestinationIn(ctx context.Context, tx *ent.Client, session *staffmembers.AuthenticatedSession, id *int64) error {
	if id != nil {
		// Keep the candidate live through commit. The Workspace lock comes first so its
		// deletion and a source transaction already writing the row can finish.
		_, err := tx.Workspace.Query().Where(workspace.ID(*id), workspaces.Live()).ForShare().OnlyID(ctx)
		if err != nil {
			return db.NotFoundAs(err, errActivityWorkspaceNotFound)
		}
	}
	before, err := tx.InstanceState.Query().Where(instancestate.ID(stateID)).ForUpdate().Only(ctx)
	if err != nil {
		return err
	}
	// Either row lock can outlast the confirmation window.
	if err := session.RequireRecentTOTP(m.now()); err != nil {
		return err
	}
	return m.writeActivityDestinationIn(ctx, tx, before.ActivityWorkspaceID, id, session.Member.ID)
}

// writeActivityDestinationIn moves the selection of the state row, which the caller holds locked,
// from one Workspace to another (nil for none), and records the change in the Instance audit log
// with the Staff member who made it, 0 when the Instance did. The same choice changes nothing.
func (m *Activity) writeActivityDestinationIn(ctx context.Context, tx *ent.Client, from, to *int64, staffMemberID int64) error {
	diff, changed := events.ChangeOf(from, to)
	if !changed {
		return nil
	}
	update := tx.InstanceState.UpdateOneID(stateID).ClearActivityWorkspaceID()
	if to != nil {
		update.SetActivityWorkspaceID(*to)
	}
	if err := update.Exec(ctx); err != nil {
		return err
	}
	return m.audit.Record(ctx, tx, instanceauditentries.RecordInput{
		StaffMemberID: staffMemberID,
		Action:        instanceauditentries.ActionActivityDestinationChange,
		Diff:          map[string]any{instancestate.FieldActivityWorkspaceID: diff},
	})
}
