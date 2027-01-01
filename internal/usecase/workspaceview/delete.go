package workspaceview

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Delete opens the Workspace's deletion under its row lock. A Workspace Staff selected for Instance
// activity is deleted like any other: the deletion clears the selection, which stops collection, and
// the Instance audit log records the change (ADR 0231). The caller has checked the Owner role.
func (u *UseCase) Delete(ctx context.Context, s *scoped.Scoped, actor events.Actor) (memberships.DeletedWorkspace, error) {
	var deleted *ent.Workspace
	err := u.bus.WithinTx(ctx, func(tx *ent.Client) error {
		d, err := u.unchecked.DeletionIn(ctx, tx, s.WorkspaceID())
		if err != nil {
			return err
		}
		if err := u.instance.ClearActivityDestinationOfIn(ctx, tx, s.WorkspaceID()); err != nil {
			return err
		}
		deleted, err = u.unchecked.ApplyDeletion(ctx, tx, d, actor)
		return err
	})
	if err != nil {
		return memberships.DeletedWorkspace{}, err
	}
	return u.memberships.DescribeDeletion(ctx, deleted)
}
