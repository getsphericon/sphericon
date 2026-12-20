package integrations

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

func (m *Module) connectTelegramWebhook(ctx context.Context, s *ent.Scoped, c connection, token string) error {
	if err := m.claimTelegram(ctx, s, 0, token); err != nil {
		return err
	}
	hook, ok := c.settings.(inbound.TelegramSettings)
	if !ok {
		return errors.New("a Telegram Integration is created with the webhook settings the app generated")
	}
	if err := m.setTelegramWebhook(ctx, token, *c.key, hook.Secret.Current, true); err != nil {
		return telegramRefusal(err, i18n.ErrorsIntegrationTelegramWebhookRefused)
	}
	return nil
}
