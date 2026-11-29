// Package confirmationemailsaving saves a Workspace's confirmation email after checking
// its From against the Workspace's verified Sending domains.
package confirmationemailsaving

import (
	"context"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces/workspacesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

// UseCase owns the verification required to save the confirmation email.
type UseCase struct{ workspaces *workspacesunchecked.Module }

// New builds the use case with the unchecked Workspace operations.
func New(now func() time.Time) *UseCase { return &UseCase{workspaces: workspacesunchecked.New(now)} }

// Save checks that the From belongs to the Workspace before saving its settings.
func (u *UseCase) Save(ctx context.Context, s *ent.Scoped, in workspaces.SetConfirmationEmailInput) (*ent.Workspace, error) {
	in.FromEmail = strings.TrimSpace(in.FromEmail)
	verified, err := sendingdomains.NewVerification().HasFrom(ctx, s, in.FromEmail)
	if err != nil {
		return nil, err
	}
	if !verified {
		return nil, workspaces.ErrConfirmationFromNotVerified.With(messaging.DomainOf(in.FromEmail))
	}
	return u.workspaces.SetConfirmationEmail(ctx, s, in)
}
