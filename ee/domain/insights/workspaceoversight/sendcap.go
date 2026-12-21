package workspaceoversight

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
)

// sentLast24h counts the messages the Workspace w sent over the last 24 hours, the figure the
// console shows next to its Send cap, through a scope over w after its row is loaded
// (docs/architecture/workspace-scoping.md, scope list item 7) and the same read as /site's (providerlimit).
func (m *Module) sentLast24h(ctx context.Context, w *ent.Workspace) (int, error) {
	return m.limits.SentLast24h(ctx, m.ent.Scoped(w.ID))
}

// GetSendCap is the Workspace's Send cap as it stands, with its sends over the last 24 hours:
// Workspace.SendCap is nil when it has none. providerlimit.ErrNoSendCaps on an Instance without
// Send caps; ErrWorkspaceNotFound for an unknown Workspace.
func (m *Module) GetSendCap(ctx context.Context, workspaceID int64) (WorkspaceDetail, error) {
	if err := m.licensed(); err != nil {
		return WorkspaceDetail{}, err
	}
	if err := m.sendCaps.Check(); err != nil {
		return WorkspaceDetail{}, err
	}
	w, err := m.workspace(ctx, workspaceID)
	if err != nil {
		return WorkspaceDetail{}, err
	}
	sent, err := m.sentLast24h(ctx, w)
	if err != nil {
		return WorkspaceDetail{}, err
	}
	return WorkspaceDetail{Workspace: w, SentLast24h: &sent}, nil
}

// SetSendCapInput is who sets a Workspace's Send cap, and the cap: PerDay messages per rolling 24
// hours, or nil for none.
type SetSendCapInput struct {
	By     *ent.StaffMember
	PerDay *int
}

// SetSendCap sets the Workspace's Send cap to in.PerDay messages per rolling 24 hours, or clears it
// with nil, as the Staff member in.By, through the same core mechanism as suspension, audited with the
// old and the new value. It reports whether the value changed. providerlimit.ErrNoSendCaps on an Instance without Send caps;
// ErrWorkspaceNotFound for an unknown Workspace.
func (m *Module) SetSendCap(ctx context.Context, workspaceID int64, in SetSendCapInput) (bool, error) {
	if err := m.licensed(); err != nil {
		return false, err
	}
	if err := m.sendCaps.Check(); err != nil {
		return false, err
	}
	w, err := m.workspace(ctx, workspaceID)
	if err != nil {
		return false, err
	}
	return m.suspend.SetSendCap(ctx, w.ID, suspension.SetSendCapInput{By: suspension.StaffMember(in.By.ID), SendCap: in.PerDay})
}
