package workspaceview

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// RestoreInput is a restore of a deleted Workspace: the Workspace by its id, the User who
// restores it, the actor the Audit log records and whether the User's session meets the Two-factor
// requirement by itself (Caller.StrongSession).
type RestoreInput struct {
	UserID        int64
	WorkspaceID   int64
	Actor         events.Actor
	StrongSession bool
}

// Restore ends the deletion of the Workspace in.WorkspaceID for a User and answers its View for them:
// it clears discarded_at, which lifts only the pending-deletion Hold (a suspension or Staff hold
// stays). A Workspace whose User's Role does not hold workspace:delete (ADR 0061), or one that is
// not deleted, is workspaces.ErrNotFound (memberships.Module.Restorable): a deleted Workspace is
// not exposed to anyone else. An Owner whom its Two-factor requirement withholds is refused as in any
// request to it (secondfactors.ErrSecondFactorRequired). A
// Workspace past its window or already erased is ErrNotRestorable (a
// lifecycle.ErrInvalidTransition). The restore's move, which records it as `workspace.restore` in
// the same transaction, is the module's unchecked operation (workspacesunchecked.Module.RestoreIn, ADR 0110): it
// needs a Membership that holds the delete Permission, which the lookup here checks.
func (u *UseCase) Restore(ctx context.Context, in RestoreInput) (View, error) {
	// An erased Workspace has no Memberships left (the erase removes them), so the lookup
	// finds nothing and the API answers 404: no one can be authorized to restore it.
	// workspaces.ErrNotRestorable of an erased row is only reachable through the table.
	owner, err := u.memberships.Restorable(ctx, in.UserID, in.WorkspaceID)
	if err != nil {
		return View{}, err
	}
	if !in.StrongSession {
		if err := u.secondFactors.CheckRequirement(ctx, owner, u.now()); err != nil {
			return View{}, err
		}
	}
	// One the release before this one made may have no Organization yet (ADR 0368).
	if owner.Edges.Workspace.OrganizationID == nil {
		if err := u.organizations.Place(ctx, owner.WorkspaceID); err != nil {
			return View{}, err
		}
	}
	err = u.bus.WithinTx(ctx, func(tx *ent.Client) error {
		// Against a deletion of its Organization (ADR 0411), after which nothing is restored.
		if err := u.organizations.HoldOfIn(ctx, tx, owner.WorkspaceID); errors.Is(err, organizations.ErrNotFound) {
			return workspaces.RefuseRestore()
		} else if err != nil {
			return err
		}
		_, err := u.unchecked.RestoreIn(ctx, tx, owner.WorkspaceID, in.Actor)
		return err
	})
	if err != nil {
		return View{}, err
	}
	// The Workspace is live again, so the User's Owner Membership resolves like any other.
	usr, err := u.users.User(ctx, in.UserID)
	if err != nil {
		return View{}, err
	}
	return u.memberView(ctx, usr, owner.WorkspaceID, in.StrongSession)
}
