package workspaceview

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces/workspacesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
)

// SetConfirmationEmail sets up the confirmation email of the Workspace of s (ADR 0013) and returns
// the Workspace as it reads now. The Workspace module holds its From to the rule of an address, and
// the address must be on a verified Sending domain of the Workspace. The check and the write hold the
// Workspace lock, which the deletion of a Sending domain takes too: a live On-site form sends this email
// (ADR 0428), so the domain it moves to is not deleted between them.
func (u *UseCase) SetConfirmationEmail(ctx context.Context, s *scoped.Scoped, in workspaces.SetConfirmationEmailInput) (*ent.Workspace, error) {
	save, err := workspacesunchecked.OpenConfirmationEmail(in)
	if err != nil {
		return nil, err
	}
	var ws *ent.Workspace
	err = u.bus.WithinWorkspaceLockTx(ctx, s, func(wl *scoped.WorkspaceLocked) error {
		verified, err := sendingdomains.NewVerification().HasFrom(ctx, wl.Scope(), save.From())
		if err != nil {
			return err
		}
		if !verified {
			return workspaces.UnverifiedConfirmationFrom(save.From().Domain())
		}
		ws, err = u.unchecked.SetConfirmationEmail(ctx, wl.Scope(), save)
		return err
	})
	return ws, err
}
