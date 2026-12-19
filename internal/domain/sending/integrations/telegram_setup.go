package integrations

import (
	"context"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/base64"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var errTelegramSetupRejected = validation.RefuseField(fieldname.Config, "Telegram rejected the sender setup", i18n.ErrorsProviderSettingsInvalid)

// telegramSetupKey reproduces only the callback identity for an attempt. The bot's
// webhook authentication secret is generated independently and never derived from it.
func telegramSetupKey(attempt connections.SetupAttempt) (string, error) {
	key, err := hkdf.Key(sha256.New, attempt.HookSeed(), nil, "sending-setup/telegram/callback", 30)
	if err != nil {
		return "", err
	}
	return "omik_" + base64.RawURLEncoding.EncodeToString(key), nil
}

func (m *Module) RepairTelegramSetup(ctx context.Context, s *ent.Scoped, connectionID int64, in CreateInput) (connections.SetupOutcome, error) {
	if in.Config.Telegram == nil || in.Config.Telegram.ConnectionID != connectionID {
		return connections.SetupOutcome{}, ErrNotFound
	}
	setup := &senderSetup{marked: true, repair: true, repairInput: repairSettings(in), outcome: connections.SetupOutcome{ConnectionID: &connectionID}}
	_, err := m.create(ctx, s, in, nil, setup)
	if errors.Is(err, errSenderUnconfirmed) {
		setup.outcome.State = connections.SetupUnconfirmed
		return setup.outcome, nil
	}
	return setup.outcome, err
}

func (m *Module) connectTelegramWebhook(ctx context.Context, s *ent.Scoped, c connection, token string) error {
	if err := m.claimTelegram(ctx, s, 0, token); err != nil {
		return err
	}
	hook, ok := c.settings.(inbound.TelegramSettings)
	if !ok {
		return errors.New("a Telegram Integration is created with the webhook settings the app generated")
	}
	drop, err := m.prepareTelegramWebhook(ctx, s, c, token)
	if err != nil {
		return err
	}
	if err := m.setTelegramWebhook(ctx, token, *c.key, hook.Secret.Current, drop); err != nil {
		if c.setup != nil {
			refused, ok := errors.AsType[*messaging.TelegramError](err)
			c.setup.remoteRefused = errors.Is(err, messaging.ErrTelegramUnauthorized) || (ok && refused.Code >= 400 && refused.Code < 500)
			if !c.setup.remoteRefused {
				return errSenderUnconfirmed
			}
			return setupTelegramRefusal(err)
		}
		return telegramRefusal(err, i18n.ErrorsIntegrationTelegramWebhookRefused)
	}
	return nil
}

// prepareTelegramWebhook authorizes an initial drop only on the first claimed
// attempt. A later attempt can inspect the remote state or explicitly repair it.
func (m *Module) prepareTelegramWebhook(ctx context.Context, s *ent.Scoped, c connection, token string) (drop bool, err error) {
	target := telegramClaimKey(token)
	setup := c.setup
	if setup == nil {
		return true, m.beginSenderRemote(ctx, s, nil, target, *c.key)
	}
	if setup.repair {
		setup.attempt, err = m.accounts.ClaimSetupRepair(ctx, s, connections.SetupRepairInput{ConnectionID: *c.connectionID, Target: target, Sender: setup.repairInput})
		if err != nil {
			return false, err
		}
	}
	*c.key, err = telegramSetupKey(setup.attempt)
	if err != nil {
		return false, err
	}
	if !setup.marked || setup.planned {
		return true, m.beginSenderRemote(ctx, s, setup, target, *c.key)
	}
	// Telegram does not report the webhook secret. Even a matching URL needs explicit repair.
	if !m.repairableTelegramWebhook(ctx, setup, target, token, *c.key) || !setup.repair {
		return false, errSenderUnconfirmed
	}
	setup.remoteAllowed = true
	return false, nil
}

func (m *Module) repairableTelegramWebhook(ctx context.Context, setup *senderSetup, target int64, token, key string) bool {
	if m.telegramWebhooks == nil || setup.attempt.RemoteTarget == nil || *setup.attempt.RemoteTarget != target ||
		setup.attempt.RemoteHookDigest == nil || !credentials.VerifySecret(key, *setup.attempt.RemoteHookDigest) {
		return false
	}
	url, ok := m.telegramWebhooks.ReadURL(ctx, token)
	return ok && (url == "" || url == m.hookURL(key))
}

func setupTelegramRefusal(err error) error {
	if errors.Is(err, messaging.ErrTelegramUnauthorized) {
		return telegramRefusal(err, i18n.ErrorsIntegrationTelegramTokenRefused)
	}
	if refusal, ok := errors.AsType[*validation.RefusalError](err); ok && refusal.Field() == fieldToken {
		return refusal
	}
	return errTelegramSetupRejected
}
