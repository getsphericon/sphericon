package integrations

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// CreateAccount saves an account and its first sender in one write: the account is checked with its
// Provider before anything is written, then it and the sender are inserted in one transaction, so a
// refusal of either, or a crash between them, leaves nothing saved.
func (m *Module) CreateAccount(ctx context.Context, s *ent.Scoped, account connections.CreateInput, sender CreateInput) (*ent.Connection, error) {
	prepared, err := m.accounts.PrepareAccount(ctx, account)
	if err != nil {
		return nil, err
	}
	view, err := m.createOnAccount(ctx, s, sender, prepared)
	if err != nil {
		return nil, underSender(err)
	}
	return m.accounts.Get(ctx, s, *view.Config.Generic.ConnectionID)
}

// RequireFirstSender refuses to save an account of a Provider that sends without its first sender:
// there is no half-saved account, so such an account is created with CreateAccount.
func (m *Module) RequireFirstSender(ctx context.Context, provider providers.ID) error {
	sending, err := m.providerCatalog.SendingName(ctx, provider)
	if err != nil || !sending.Sends {
		return err
	}
	return refuse(fieldname.Sender, i18n.ErrorsConnectionSenderRequired, map[string]any{providerKey: sending.Name})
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
