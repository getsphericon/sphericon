package integrations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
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
		Config: ConfigInput{Vonage: &VonageConfig{
			From: in.Account.Sender.From, Dependencies: in.Account.Sender.Dependencies,
		}},
	}, account)
}
