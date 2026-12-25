package integrations

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

// Bot is the bot a sender of the Telegram Channel is, built from the credentials of its account: what
// the Ingest hook answers a button press through, and what a send goes through.
func (m *Ingest) Bot(ctx context.Context, s *ent.Scoped, row *ent.Integration) (messaging.TelegramBot, error) {
	if row.ConnectionID == nil {
		return nil, fmt.Errorf("%w: integration %d has no account", messaging.ErrUnusableConfig, row.ID)
	}
	account, err := m.connections.Authorize(ctx, s, *row.ConnectionID, false)
	if err != nil {
		return nil, err
	}
	return m.catalog.BuildTelegram(messaging.Deps{AccountAuthorization: AuthorizationOf(account)})
}

// AuthorizationOf is what a sender is built with to send through an account of any Provider: its
// credentials and whether the account's Provider reports deliveries back.
func AuthorizationOf(account connections.SMSAccount) messaging.AccountAuthorization {
	return messaging.AccountAuthorization{
		Provider: account.Provider, SettingsVersion: account.Version, Credentials: account.SendCredentials(), AccountID: account.AccountID,
		DeliveryReports: len(account.CallbackCredentials()) != 0,
	}
}
