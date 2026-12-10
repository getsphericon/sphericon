package workspaceview

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrActivityDestination asks the Owner to have Staff move or clear the selected destination.
var ErrActivityDestination = validation.Conflict("workspaces: ask Staff to clear or change the Instance activity destination before deleting this Workspace", i18n.ErrorsWorkspaceActivityDestination)

// Delete opens the Workspace's deletion under its row lock and refuses to discard the Instance
// activity destination. The caller has checked the Owner role.
func (u *UseCase) Delete(ctx context.Context, s *ent.Scoped, actor events.Actor, typedName string) (memberships.DeletedWorkspace, error) {
	var deleted *ent.Workspace
	err := u.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		d, err := u.unchecked.DeletionIn(ctx, tx, s.WorkspaceID(), typedName)
		if err != nil {
			return err
		}
		destination, err := u.instance.ReadActivityDestinationIn(ctx, tx)
		if err != nil {
			return err
		}
		if destination != nil && *destination == s.WorkspaceID() {
			return ErrActivityDestination
		}
		deleted, err = u.unchecked.ApplyDeletion(ctx, tx, d, actor)
		return err
	})
	if err != nil {
		return memberships.DeletedWorkspace{}, err
	}
	return u.memberships.DescribeDeletion(ctx, deleted)
}
