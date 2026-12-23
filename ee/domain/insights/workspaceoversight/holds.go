package workspaceoversight

import (
	"context"
	"slices"
	"strconv"

	"github.com/getsphericon/sphericon/ee/domain/identity/servicecredentials"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// HoldInput is what a setter states about a hold.
type HoldInput = holds.Input

// HoldChange is the outcome of setting or clearing a hold.
type HoldChange = holds.Change

// SetHoldInput is a hold a Service credential sets: the credential, the hold's key and what it
// states about the hold.
type SetHoldInput struct {
	Credential *ent.ServiceCredential
	Key        string
	Hold       HoldInput
}

// ClearHoldInput is a hold a Service credential clears: the credential and the hold's key.
type ClearHoldInput struct {
	Credential *ent.ServiceCredential
	Key        string
}

// SetHold sets the hold under in.Key on a Workspace, or renews it when it exists: one call
// does both and repeating it is harmless. It is recorded in the Audit log under the
// credential's name. The rules of a hold are its owner's (holds.Holds.Set), with the expiry checked
// against the configured maximum. ErrWorkspaceNotFound for an unknown Workspace.
//
// The service endpoints scope over the one Workspace the call names, after its row is
// loaded (docs/architecture/workspace-scoping.md, list item 7).
func (m *Module) SetHold(ctx context.Context, workspaceID int64, in SetHoldInput) (HoldChange, error) {
	if err := m.licensed(); err != nil {
		return HoldChange{}, err
	}
	s, err := m.holdScope(ctx, in.Credential, workspaceID)
	if err != nil {
		return HoldChange{}, err
	}
	return m.holds.Set(ctx, s, holds.SetInput{Key: in.Key, SetBy: in.Credential.Name, Hold: in.Hold})
}

// ClearHold removes the hold under in.Key. Clearing a missing hold succeeds. It is recorded
// in the Audit log under the credential's name. ErrWorkspaceNotFound for an unknown Workspace.
func (m *Module) ClearHold(ctx context.Context, workspaceID int64, in ClearHoldInput) (HoldChange, error) {
	if err := m.licensed(); err != nil {
		return HoldChange{}, err
	}
	s, err := m.holdScope(ctx, in.Credential, workspaceID)
	if err != nil {
		return HoldChange{}, err
	}
	return m.holds.Clear(ctx, s, holds.ClearInput{Key: in.Key})
}

// ErrHoldNotFound is a key under which the Staff member holds nothing active.
var ErrHoldNotFound = validation.NotFound("staff: hold not found", i18n.ErrorsHoldNotFound)

// GetStaffHoldInput identifies the acting Staff member and the key of the hold they read.
type GetStaffHoldInput struct {
	By  *ent.StaffMember
	Key string
}

// GetStaffHold is the active hold the Staff member in.By set under in.Key on the Workspace.
// ErrHoldNotFound when there is none or it lapsed; ErrWorkspaceNotFound for an unknown Workspace.
func (m *Module) GetStaffHold(ctx context.Context, workspaceID int64, in GetStaffHoldInput) (*ent.Hold, error) {
	if err := m.licensed(); err != nil {
		return nil, err
	}
	w, err := m.workspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	rows, err := m.holdsOf(ctx, w)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(rows, func(row *ent.Hold) bool {
		return row.Key == in.Key && row.StaffMemberID != nil && *row.StaffMemberID == in.By.ID
	})
	if i < 0 {
		return nil, ErrHoldNotFound
	}
	return rows[i], nil
}

// SetStaffHoldInput is a hold a Staff member sets or renews under their own key.
type SetStaffHoldInput struct {
	By   *ent.StaffMember
	Key  string
	Hold HoldInput
}

// SetStaffHold sets or renews the hold, with its Staff member as the Workspace Audit actor.
func (m *Module) SetStaffHold(ctx context.Context, workspaceID int64, in SetStaffHoldInput) (bool, error) {
	s, err := m.staffHoldScope(ctx, workspaceID, in.By.ID)
	if err != nil {
		return false, err
	}
	change, err := m.holds.Set(ctx, s, holds.SetInput{
		Key: in.Key, SetBy: events.StaffLabel, StaffMemberID: &in.By.ID, Hold: in.Hold,
	})
	return change.Changed, err
}

// ClearStaffHoldInput identifies the acting Staff member and the hold's key.
type ClearStaffHoldInput struct {
	By  *ent.StaffMember
	Key string
}

// ClearStaffHold clears a hold owned by the acting Staff member.
func (m *Module) ClearStaffHold(ctx context.Context, workspaceID int64, in ClearStaffHoldInput) (bool, error) {
	s, err := m.staffHoldScope(ctx, workspaceID, in.By.ID)
	if err != nil {
		return false, err
	}
	change, err := m.holds.Clear(ctx, s, holds.ClearInput{Key: in.Key, StaffMemberID: &in.By.ID})
	return change.Changed, err
}

func (m *Module) staffHoldScope(ctx context.Context, workspaceID, staffID int64) (*ent.Scoped, error) {
	if err := m.licensed(); err != nil {
		return nil, err
	}
	s, err := m.scopeOver(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	return m.bus.Act(s, events.Actor{Kind: events.ActorStaff, ID: strconv.FormatInt(staffID, 10)}), nil
}

// ActiveServiceHolds lists a Workspace’s active Service holds, by key.
// ErrWorkspaceNotFound for an unknown Workspace.
func (m *Module) ActiveServiceHolds(ctx context.Context, workspaceID int64) ([]*ent.Hold, error) {
	if err := m.licensed(); err != nil {
		return nil, err
	}
	w, err := m.workspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	rows, err := m.holdsOf(ctx, w)
	return slices.DeleteFunc(rows, func(row *ent.Hold) bool { return row.StaffMemberID != nil }), err
}

// holdsOf lists the holds of the Workspace of the row w that are active now, by key. The module's
// holds are the Edition's, which honour Staff holds under the `staff` license: every caller has
// checked it.
func (m *Module) holdsOf(ctx context.Context, w *ent.Workspace) ([]*ent.Hold, error) {
	st, err := m.holds.StandingWith(ctx, m.ent.Scoped(w.ID), w)
	if err != nil {
		return nil, err
	}
	return st.Holds(), nil
}

// holdScope loads the Workspace row and scopes over it, acting as the credential.
func (m *Module) holdScope(ctx context.Context, cred *ent.ServiceCredential, workspaceID int64) (*ent.Scoped, error) {
	s, err := m.scopeOver(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	return m.bus.Act(s, servicecredentials.ServiceActor(cred)), nil
}
