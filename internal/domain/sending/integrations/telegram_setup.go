package integrations

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

func (m *Module) connectTelegramWebhook(ctx context.Context, s *ent.Scoped, c connection, token string) error {
	if err := m.claimTelegram(ctx, s, 0, token); err != nil {
		return err
	}
	secret := c.settings.Values[telegramSecret]
	if c.settings.Adapter != telegramAdapter || secret == "" {
		return errors.New("a Telegram Integration is created with the webhook settings the app generated")
	}
	if err := m.setTelegramWebhook(ctx, token, *c.key, secret, true); err != nil {
		return telegramRefusal(err, i18n.ErrorsIntegrationTelegramWebhookRefused)
	}
	return nil
}
