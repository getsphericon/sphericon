package integrations

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// CreateAccount saves an account and its first sender together. A refusal of either leaves nothing
// saved: the account is checked with its Provider before it is written, a refused sender takes the
// account it was written for with it, and a Provider that was already pointed at the sender is let
// go by the sender's own write.
func (m *Module) CreateAccount(ctx context.Context, s *ent.Scoped, account connections.CreateInput, sender CreateInput) (*ent.Connection, error) {
	created, err := m.accounts.Create(ctx, s, account)
	if err != nil {
		return nil, err
	}
	sender.Config = configOnAccount(sender.Config, created.ID)
	if _, err := m.Create(ctx, s, sender); err != nil {
		err = underSender(err)
		// The request is over, so a cancelled context must not keep the account.
		if withdrawn := m.accounts.Withdraw(context.WithoutCancel(ctx), s, created.ID); withdrawn != nil {
			err = errors.Join(err, withdrawn)
		}
		return nil, err
	}
	return created, nil
}

// configOnAccount names the Connection a sender sends through.
func configOnAccount(config ConfigInput, connectionID int64) ConfigInput {
	switch {
	case config.SMS != nil:
		sender := *config.SMS
		sender.ConnectionID = connectionID
		config.SMS = &sender
	case config.Generic != nil:
		sender := *config.Generic
		sender.ConnectionID = &connectionID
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
