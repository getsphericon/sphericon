package integrations

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Bot is the bot a sender of the Telegram Channel is, built from the credentials of its account: what
// the Ingest hook answers a button press through, and what a send goes through.
func (m *Module) Bot(ctx context.Context, s *ent.Scoped, row *ent.Integration) (messaging.TelegramBot, error) {
	if row.ConnectionID == nil {
		return nil, fmt.Errorf("%w: integration %d has no account", messaging.ErrUnusableConfig, row.ID)
	}
	account, err := m.accounts.Authorization(ctx, s, *row.ConnectionID, false)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(telegram.Config{Token: account.Settings["token"]})
	if err != nil {
		return nil, err
	}
	return m.catalog.BuildTelegram(providers.Provider(account.Provider), raw)
}
