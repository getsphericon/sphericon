package integrations

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// ManagedInput is an operator-managed account of any Provider, with its first sender.
type ManagedInput struct {
	Account connections.ManagedInput
	// Channel is what the first sender sends on, and Sender its values in the Provider's use schema
	// for the Channel's Capability.
	Channel   channels.Channel
	Sender    map[string]string
	IsDefault bool
}

// ProvisionManaged creates an operator-managed account and its first sender in one write. The
// Provider is the account's own: the Channel's use schema in its manifest decides what the sender
// takes. A deleted Workspace is workspaces.ErrNotFound: the operator names one by its id.
func (m *Module) ProvisionManaged(ctx context.Context, s *scoped.Scoped, in ManagedInput) (View, error) {
	workspace, err := s.Workspace(ctx)
	if err != nil {
		return View{}, err
	}
	if workspace.DiscardedAt != nil {
		return View{}, workspaces.ErrNotFound
	}
	account, err := m.connections.PrepareManaged(ctx, in.Account)
	if err != nil {
		return View{}, err
	}
	use, err := m.providerCatalog.SenderUse(ctx, in.Account.ProviderID, in.Channel)
	if err != nil {
		return View{}, err
	}
	// The operator gives the sender's fields in one set, as the account's.
	sender := use.Schema.Split(in.Sender)
	return m.createOnAccount(ctx, s, CreateInput{
		IsDefault: in.IsDefault,
		Config: ConfigInput{Generic: &GenericConfig{
			ProviderID: in.Account.ProviderID, Channel: in.Channel, Values: sender.Values, Secrets: sender.Secrets,
		}},
	}, account)
}
