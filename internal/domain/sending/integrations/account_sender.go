package integrations

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// CreateAccount saves an account and its first sender together. A refusal of either leaves nothing
// saved: the account is checked with its Provider before it is written, a refused sender takes the
// account it was written for with it, and a Provider that was already pointed at the sender is let
// go by the sender's own write.
func (m *Module) CreateAccount(ctx context.Context, s *ent.Scoped, account connections.CreateInput, sender CreateInput) (*ent.Connection, error) {
	if err := m.checkNewTelegramAccount(ctx, s, account, sender); err != nil {
		return nil, err
	}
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

// checkNewTelegramAccount rejects a bot already claimed before the account is created. The sender's
// own write checks the claim again under the same Provider resource lock.
func (m *Module) checkNewTelegramAccount(ctx context.Context, s *ent.Scoped, account connections.CreateInput, sender CreateInput) error {
	token := account.Authorization[fieldname.Token]
	if sender.Config.Telegram == nil || !telegram.ValidToken(token) {
		return nil
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		err := m.claimTelegram(ctx, ts, 0, token)
		if refusal, ok := errors.AsType[*validation.RefusalError](err); ok && refusal.Field() == fieldToken {
			return refusal.On(validation.Nested(fieldname.Authorization, fieldname.Token))
		}
		return err
	})
}

// configOnAccount names the Connection a sender sends through.
func configOnAccount(config ConfigInput, connectionID int64) ConfigInput {
	switch {
	case config.SMTP != nil:
		sender := *config.SMTP
		sender.ConnectionID = connectionID
		config.SMTP = &sender
	case config.SES != nil:
		sender := *config.SES
		sender.ConnectionID = connectionID
		config.SES = &sender
	case config.SMS != nil:
		sender := *config.SMS
		sender.ConnectionID = connectionID
		config.SMS = &sender
	case config.Telegram != nil:
		sender := *config.Telegram
		sender.ConnectionID = connectionID
		config.Telegram = &sender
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
