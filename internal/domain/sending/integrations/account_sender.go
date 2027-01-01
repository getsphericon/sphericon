package integrations

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// CreateAccount saves an account and its first sender in one write: the account is checked with its
// Provider before anything is written, then it and the sender are inserted in one transaction, so a
// refusal of either, or a crash between them, leaves nothing saved. A Provider that does not send
// takes no sender (nil); one that sends refuses an account without its first sender.
func (m *Module) CreateAccount(ctx context.Context, s *scoped.Scoped, account connections.CreateInput, first *CreateInput) (connections.Account, error) {
	if first == nil {
		if err := m.requireFirstSender(ctx, account.ProviderID); err != nil {
			return connections.Account{}, err
		}
		return m.connections.Create(ctx, s, account)
	}
	sender := *first
	prepared, err := m.connections.PrepareAccount(ctx, account)
	if err != nil {
		return connections.Account{}, err
	}
	view, err := m.createOnAccount(ctx, s, sender, prepared)
	if err != nil {
		return connections.Account{}, underSender(err)
	}
	return m.connections.Account(ctx, s, *view.Config.Generic.ConnectionID)
}

// requireFirstSender refuses to save an account of a Provider that sends without its first sender:
// there is no half-saved account, so such an account is created with its sender.
func (m *Module) requireFirstSender(ctx context.Context, provider providers.ID) error {
	name, err := m.providerCatalog.SendingName(ctx, provider)
	if err != nil || name == "" {
		return err
	}
	return refuse(fieldname.Sender, i18n.ErrorsConnectionSenderRequired, map[string]any{providerKey: name})
}

// withPendingAccount marks the sender as one of the account its own transaction inserts: it names
// no Connection yet.
func withPendingAccount(config ConfigInput, account *connections.PreparedAccount) ConfigInput {
	if config.Generic != nil {
		sender := *config.Generic
		sender.pending = account
		config.Generic = &sender
	}
	return config
}

// underSender reports a refused sender where the request holds it.
func underSender(err error) error {
	if form, ok := errors.AsType[*validation.FieldsError](validation.Fields(err)); ok {
		return form.Under(fieldname.Sender)
	}
	return err
}
