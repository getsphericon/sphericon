package integrations

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

// Bot is the bot the Ingest hook answers a button press through. A press is answered on a paused
// account too, which a send does not go through (messaging.Resolver.TelegramBot).
func (m *Ingest) Bot(ctx context.Context, s *ent.Scoped, row *ent.Integration) (messaging.TelegramBot, error) {
	if row.ConnectionID == nil {
		return nil, fmt.Errorf("%w: integration %d has no account", messaging.ErrUnusableConfig, row.ID)
	}
	account, err := m.connections.Authorize(ctx, s, *row.ConnectionID)
	if err != nil {
		return nil, err
	}
	return messaging.ExecutorTelegramBot{Authorization: AuthorizationOf(account), Executor: m.bots}, nil
}

// SendAuthorization is how the sender resolver authorizes an account: authorize, which is
// connections.Module.AuthorizeToSend, with why an account cannot send in messaging's words.
func SendAuthorization(
	authorize func(context.Context, *ent.Scoped, int64) (connections.OpenedAccount, error),
) func(context.Context, *ent.Scoped, int64) (messaging.AccountAuthorization, error) {
	return func(ctx context.Context, s *ent.Scoped, id int64) (messaging.AccountAuthorization, error) {
		account, err := authorize(ctx, s, id)
		// Before ErrNotFound: settings of a version that is not read are both.
		if errors.Is(err, connections.ErrSettingsUnopened) {
			return messaging.AccountAuthorization{}, fmt.Errorf("%w: %w", messaging.ErrSettingsUnusable, err)
		}
		// A Provider the executor does not know has no sender to be built: the same answer as an account
		// that is gone, not a failure of whatever lists the senders.
		if errors.Is(err, connections.ErrNotFound) || errors.Is(err, providercatalog.ErrSetupUnsupported) {
			return messaging.AccountAuthorization{}, messaging.ErrNoProvider
		}
		if err != nil {
			return messaging.AccountAuthorization{}, err
		}
		return AuthorizationOf(account), nil
	}
}

// AuthorizationOf is what a sender is built with to send through an account of any Provider: its
// credentials and whether the account's Provider reports deliveries back.
func AuthorizationOf(account connections.OpenedAccount) messaging.AccountAuthorization {
	return messaging.AccountAuthorization{
		Provider: account.Provider, SettingsVersion: account.Version, Credentials: account.SendCredentials(), AccountID: account.AccountID,
		DeliveryReports: len(account.CallbackCredentials()) != 0,
	}
}
