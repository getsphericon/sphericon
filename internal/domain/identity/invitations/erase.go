package invitations

import (
	"context"

	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/invitationworkspace"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// The erase of a Workspace (ADR 0043) takes its part of every Invitation, pending or accepted, and
// keeps one that admits to another Workspace (ADR 0411).

// ToEraseIn is up to limit ids of the Invitations that admit to the Workspace s, read on the
// transaction s is bound to.
func (m *Module) ToEraseIn(ctx context.Context, s *scoped.Scoped, limit int) ([]int64, error) {
	u, err := m.bus.UnscopedIn(s)
	if err != nil {
		return nil, err
	}
	return u.Invitation.Query().Where(AdmitsTo(s.WorkspaceID())).Limit(limit).IDs(ctx)
}

// EraseIn takes the Workspace s out of the Invitations of ids, on the transaction s is bound to, and
// deletes those left with no Workspace. It records nothing: the Workspace's Audit log goes with it.
func (m *Module) EraseIn(ctx context.Context, s *scoped.Scoped, ids []int64) error {
	u, err := m.bus.UnscopedIn(s)
	if err != nil {
		return err
	}
	if _, err := s.InvitationWorkspace().Delete().Where(invitationworkspace.InvitationIDIn(ids...)).Exec(ctx); err != nil {
		return err
	}
	_, err = u.Invitation.Delete().Where(invitation.IDIn(ids...), invitation.Not(invitation.HasPlaces())).Exec(ctx)
	return err
}
