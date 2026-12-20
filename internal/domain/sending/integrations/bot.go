package integrations

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

// Bot is the bot a sender of the Telegram Channel is, built from the credentials of its account: what
// the Ingest hook answers a button press through, and what a send goes through.
func (m *Module) Bot(ctx context.Context, s *ent.Scoped, row *ent.Integration) (messaging.TelegramBot, error) {
	if row.ConnectionID == nil {
		return nil, fmt.Errorf("%w: integration %d has no account", messaging.ErrUnusableConfig, row.ID)
	}
	account, err := m.accounts.Authorize(ctx, s, *row.ConnectionID, false)
	if err != nil {
		return nil, err
	}
	return m.catalog.BuildTelegram(messaging.Deps{SMSAuthorization: messaging.SMSAuthorization{
		Provider: account.Provider, SettingsVersion: account.Version, Credentials: account.SendCredentials(),
	}})
}
