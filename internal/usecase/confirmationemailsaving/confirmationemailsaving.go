// Package confirmationemailsaving saves a Workspace's confirmation email after checking
// its From against the Workspace's verified Sending domains.
package confirmationemailsaving

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces/workspacesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

// UseCase owns the verification required to save the confirmation email.
type UseCase struct{ workspaces *workspacesunchecked.Module }

// New builds the use case with the unchecked Workspace operations, over the bus and the Instance
// clock they take.
func New(bus *events.Bus, now func() time.Time) *UseCase {
	return &UseCase{workspaces: workspacesunchecked.New(bus, now)}
}

// Save opens the save of the settings, whose From the Workspace module holds to the rule of an
// address, checks that the From belongs to a verified Sending domain of the Workspace, then saves
// them.
func (u *UseCase) Save(ctx context.Context, s *ent.Scoped, in workspaces.SetConfirmationEmailInput) (*ent.Workspace, error) {
	save, err := workspacesunchecked.OpenConfirmationEmail(in)
	if err != nil {
		return nil, err
	}
	verified, err := sendingdomains.NewVerification().HasFrom(ctx, s, save.From())
	if err != nil {
		return nil, err
	}
	if !verified {
		return nil, workspaces.UnverifiedConfirmationFrom(messaging.DomainOf(save.From()))
	}
	return u.workspaces.SetConfirmationEmail(ctx, s, save)
}
