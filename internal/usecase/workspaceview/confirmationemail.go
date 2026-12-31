package workspaceview

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces/workspacesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
)

// SetConfirmationEmail sets up the confirmation email of the Workspace of s (ADR 0013) and returns
// the Workspace as it reads now. The Workspace module holds its From to the rule of an address, and
// the address must be on a verified Sending domain of the Workspace.
func (u *UseCase) SetConfirmationEmail(ctx context.Context, s *ent.Scoped, in workspaces.SetConfirmationEmailInput) (*ent.Workspace, error) {
	save, err := workspacesunchecked.OpenConfirmationEmail(in)
	if err != nil {
		return nil, err
	}
	verified, err := sendingdomains.NewVerification().HasFrom(ctx, s, save.From())
	if err != nil {
		return nil, err
	}
	if !verified {
		return nil, workspaces.UnverifiedConfirmationFrom(save.From().Domain())
	}
	return u.unchecked.SetConfirmationEmail(ctx, s, save)
}
