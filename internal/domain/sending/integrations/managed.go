package integrations

import (
	"context"

	"github.com/getsphericon/integrations/providers/vonage"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

type ManagedVonageInput struct {
	Account   connections.ManagedVonageInput
	IsDefault bool
}

// ProvisionManagedVonage creates an operator-managed account and its first approved sender atomically.
func (m *Module) ProvisionManagedVonage(ctx context.Context, s *ent.Scoped, in ManagedVonageInput) (View, error) {
	account, err := m.accounts.PrepareManagedVonage(ctx, in.Account)
	if err != nil {
		return View{}, err
	}
	return m.create(ctx, s, CreateInput{
		IsDefault: in.IsDefault,
		Config: ConfigInput{Generic: &GenericConfig{
			ProviderID: vonage.ID, Channel: channels.SMS, Values: in.Account.Sender.Settings, accountPending: true,
		}},
	}, account)
}
