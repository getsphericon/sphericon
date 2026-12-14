package integrations

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/preset"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A Telegram Integration is a Workspace's own bot (spec #962, "Channel and Integration"). Saving it
// connects the bot before the save commits: getMe says which bot the token is of, and setWebhook
// points the bot's updates at the Integration's Ingest hook. The Integration holds the bot's
// webhook while it is enabled and kept; every write that changes that, or the hook URL, calls
// Telegram.

// telegramPerSecond is Telegram's bulk limit of a bot: about 30 messages a second, stored as the
// provider's side of the Provider limit (ADR 0023) when the bot connects.
const telegramPerSecond = 30

// telegramUpdates are the update kinds the webhook asks for: messages (a /start, a reply), button
// presses and the bot's membership in a chat (a block).
var telegramUpdates = []string{"message", "callback_query", "my_chat_member"}

// telegramTimeout bounds the Bot API calls of one write.
const telegramTimeout = 30 * time.Second

// TelegramConfig is the write side of a Telegram Integration: the bot token. Blank on an update
// keeps the stored token.
type TelegramConfig struct {
	Token string
}

// RedactedTelegram is the read side: which bot it is, as getMe said when it was connected.
type RedactedTelegram struct {
	BotID    int64
	Username string
}

// telegramParams are the params of the telegram Preset: the webhook's secret token, which sphericon
// generates and never shows. rand.Text is base32, within what Telegram takes ([A-Za-z0-9_-]).
func telegramParams() map[string]any {
	return map[string]any{"secret": rand.Text() + rand.Text()}
}

// holdsWebhook reports whether an Integration in this state holds its bot's webhook: enabled and
// kept.
func holdsWebhook(enabled bool, archivedAt *time.Time) bool { return enabled && archivedAt == nil }

// telegramConfigOf opens a Telegram Integration's stored config.
func (m *Module) telegramConfigOf(row *ent.Integration) (telegram.Config, error) {
	plaintext, err := m.cipher.Decrypt(row.ConfigEncrypted)
	if err != nil {
		return telegram.Config{}, err
	}
	var c telegram.Config
	err = json.Unmarshal(plaintext, &c)
	return c, err
}

// bot builds the bot of token through the catalog.
func (m *Module) bot(token string) (messaging.TelegramBot, error) {
	raw, err := json.Marshal(telegram.Config{Token: token})
	if err != nil {
		return nil, err
	}
	return m.catalog.BuildTelegram(providers.Telegram, raw)
}

// Bot is the bot a Telegram Integration is, built from its stored token: what the Ingest hook
// answers a button press through.
func (m *Module) Bot(row *ent.Integration) (messaging.TelegramBot, error) {
	cfg, err := m.telegramConfigOf(row)
	if err != nil {
		return nil, fmt.Errorf("open the config of integration %d: %w", row.ID, err)
	}
	return m.bot(cfg.Token)
}

// identify asks Telegram which bot token is of. A token Telegram does not accept is a refusal on
// the token field; another refusal, or Telegram out of reach, is a refusal of the config.
func (m *Module) identify(ctx context.Context, token string) (messaging.TelegramBotInfo, error) {
	b, err := m.bot(token)
	if err != nil {
		return messaging.TelegramBotInfo{}, tokenFormatError()
	}
	ctx, cancel := context.WithTimeout(ctx, telegramTimeout)
	defer cancel()
	info, err := b.GetMe(ctx)
	if err != nil {
		return messaging.TelegramBotInfo{}, telegramRefusal(err, i18n.ErrorsIntegrationTelegramRefused)
	}
	return info, nil
}

// register points token's bot at the hook of key, with the Integration's secret. drop clears the
// updates waiting for the bot: only the first connect of a new Integration passes it, so that no
// queued /stop, block or button press of a known bot is lost later.
func (m *Module) register(ctx context.Context, token, key, secret string, drop bool) error {
	b, err := m.bot(token)
	if err != nil {
		return tokenFormatError()
	}
	ctx, cancel := context.WithTimeout(ctx, telegramTimeout)
	defer cancel()
	err = b.SetWebhook(ctx, messaging.TelegramWebhook{
		URL: m.hookURL(key), SecretToken: secret, AllowedUpdates: telegramUpdates, DropPendingUpdates: drop,
	})
	if err != nil {
		return telegramRefusal(err, i18n.ErrorsIntegrationTelegramWebhookRefused)
	}
	return nil
}

// release removes the webhook of a Telegram Integration's bot, best effort: a failure is logged
// and never blocks the write that let the bot go.
func (m *Module) release(ctx context.Context, row *ent.Integration) {
	cfg, err := m.telegramConfigOf(row)
	if err != nil {
		slog.WarnContext(ctx, "telegram: open the config to delete the bot's webhook failed", "integration_id", row.ID, "err", err)
		return
	}
	m.releaseToken(ctx, row.ID, cfg.Token)
}

// heldByAnother reports whether a live Telegram Integration (Live) other than the one of the id, in
// any Workspace, is of the bot of token: one that holds the bot's webhook now. The read spans every
// Workspace, so no scope's Query leaves the discarded ones out, and it does. A bot is known by
// its id, the token's part before the colon, which a new token of the bot keeps. An Integration
// whose config does not open is passed over: it cannot be told apart.
func (m *Module) heldByAnother(ctx context.Context, client *ent.Unscoped, id int64, token string) (bool, error) {
	kept, err := client.Integration.Query().
		Where(integration.ProviderEQ(providers.Telegram), integration.DiscardedAtIsNil(), Live(), integration.IDNEQ(id)).
		All(ctx)
	if err != nil {
		return false, err
	}
	bot := botOf(token)
	for _, other := range kept {
		cfg, err := m.telegramConfigOf(other)
		if err != nil {
			slog.WarnContext(ctx, "telegram: open the config of a kept bot failed", "integration_id", other.ID, "err", err)
			continue
		}
		if botOf(cfg.Token) == bot {
			return true, nil
		}
	}
	return false, nil
}

// botOf is the bot id a token is of: its part before the colon (telegram.ValidToken).
func botOf(token string) string {
	bot, _, _ := strings.Cut(strings.TrimSpace(token), ":")
	return bot
}

// releaseToken removes the webhook of token's bot, best effort.
func (m *Module) releaseToken(ctx context.Context, integrationID int64, token string) {
	b, err := m.bot(token)
	if err == nil {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), telegramTimeout)
		defer cancel()
		err = b.DeleteWebhook(ctx)
	}
	if err != nil {
		slog.WarnContext(ctx, "telegram: delete the bot's webhook failed", "integration_id", integrationID, "err", err)
	}
}

// connectTelegram connects the bot of a new Telegram Integration: getMe, then, when it is created
// enabled, setWebhook at the hook of the key with drop_pending_updates (the first connect clears
// what another tool left queued), with the webhook secret of its params. It returns the config to
// store, with the bot's id and @username, and, for a bot it registered, the release of the
// webhook if the save then fails.
func (m *Module) connectTelegram(ctx context.Context, c connection) (plaintext []byte, undo func(), err error) {
	var stored telegram.Config
	if err := json.Unmarshal(c.plaintext, &stored); err != nil {
		return nil, nil, err
	}
	token := stored.Token
	if token == "" || !telegram.ValidToken(token) {
		return nil, nil, tokenFormatError()
	}
	info, err := m.identify(ctx, token)
	if err != nil {
		return nil, nil, err
	}
	if c.enabled {
		if err := m.register(ctx, token, c.key, currentSecret(c.params["secret"]), true); err != nil {
			return nil, nil, err
		}
	}
	plaintext, err = json.Marshal(telegram.Config{Token: token, BotID: info.ID, Username: info.Username})
	if err != nil || !c.enabled {
		return plaintext, nil, err
	}
	return plaintext, func() { m.releaseToken(ctx, 0, token) }, nil
}

// editTelegram validates an Update of a Telegram Integration and connects its bot as the edit asks,
// before the save commits: a new token must be of the same bot (getMe), and an Integration that
// holds the webhook after the edit registers it again when the token changed or it was just
// enabled, keeping the pending updates. The same token saved again changes nothing, unless Telegram
// refused it at a send: the Owner saves it once the bot works again, and it is checked anew and the
// hold goes. An Integration that lets the webhook go removes it once the save commits.
func (m *Module) editTelegram(ctx context.Context, row *ent.Integration, in UpdateInput) (configEdit, error) {
	stored, err := m.telegramConfigOf(row)
	if err != nil {
		return configEdit{}, err
	}
	next := stored
	cfg, configGiven := in.Config.Get()
	if configGiven {
		if cfg.Telegram == nil {
			return configEdit{}, refuse(fieldname.Config, i18n.ErrorsIntegrationKindMismatch, nil)
		}
		if token := tokenOf(cfg.Telegram); token != "" {
			if !telegram.ValidToken(token) {
				return configEdit{}, tokenFormatError()
			}
			next.Token = token
		}
	}
	tokenChanged := next.Token != stored.Token
	was := holdsWebhook(row.Enabled, row.DiscardedAt)
	will := holdsWebhook(*in.Enabled.Over(&row.Enabled), row.DiscardedAt)
	connect := will && (tokenChanged || !was)
	recheck := configGiven && providerlimit.Refused(row) != nil

	if tokenChanged || connect || recheck {
		info, err := m.identify(ctx, next.Token)
		if err != nil {
			return configEdit{}, err
		}
		if info.ID != stored.BotID {
			return configEdit{}, refuse(fieldToken, i18n.ErrorsIntegrationTelegramOtherBot, nil)
		}
		next.Username = info.Username
	}
	if connect {
		if err := m.reconnect(ctx, row, next.Token, row.IngestKey); err != nil {
			return configEdit{}, err
		}
	}
	out := configEdit{connected: connect}
	if was && !will {
		out.afterCommit = m.release
	}
	// A config sealed anew is what lifts the hold (applyEdit), so a re-checked one is stored again.
	if next != stored || recheck {
		raw, err := json.Marshal(next)
		if err != nil {
			return configEdit{}, err
		}
		enc, err := m.cipher.Encrypt(raw)
		if err != nil {
			return configEdit{}, err
		}
		out.sealed = &enc
	}
	return out, nil
}

// repointTelegram registers the bot of a Telegram Integration that holds its webhook at the hook
// of a new key, keeping the pending updates; Telegram's refusal refuses the new key. The config
// stays as it is.
func (m *Module) repointTelegram(ctx context.Context, row *ent.Integration, key string) (*string, error) {
	if !holdsTelegramWebhook(row) {
		return nil, nil
	}
	cfg, err := m.telegramConfigOf(row)
	if err != nil {
		return nil, err
	}
	return nil, m.reconnect(ctx, row, cfg.Token, key)
}

// holdsTelegramWebhook reports whether a Telegram Integration holds its bot's webhook: a kept one
// that is enabled.
func holdsTelegramWebhook(row *ent.Integration) bool {
	return holdsWebhook(row.Enabled, row.DiscardedAt)
}

// releaseDeletedTelegram lets the bot of a deleted Telegram Integration go of its webhook
// (ReleaseWebhook), unless a kept Integration of any Workspace is of the bot now.
func (m *Module) releaseDeletedTelegram(ctx context.Context, client *ent.Unscoped, row *ent.Integration) error {
	cfg, err := m.telegramConfigOf(row)
	if err != nil {
		slog.WarnContext(ctx, "telegram: open the config to delete the bot's webhook failed", "integration_id", row.ID, "err", err)
		return nil
	}
	held, err := m.heldByAnother(ctx, client, row.ID, cfg.Token)
	if err != nil || held {
		return err
	}
	m.releaseToken(ctx, row.ID, cfg.Token)
	return nil
}

// redactTelegram is the read side of a stored Telegram config: which bot it is, never the token.
func redactTelegram(plaintext []byte) (RedactedConfig, error) {
	var c telegram.Config
	if err := json.Unmarshal(plaintext, &c); err != nil {
		return RedactedConfig{}, err
	}
	return RedactedConfig{Telegram: &RedactedTelegram{BotID: c.BotID, Username: c.Username}}, nil
}

// secretOf is the webhook secret a Telegram Integration's params hold.
func (m *Module) secretOf(row *ent.Integration) (string, error) {
	params, err := m.Params(row)
	if err != nil {
		return "", err
	}
	return currentSecret(params["secret"]), nil
}

// reconnect registers a stored Telegram Integration's bot at the hook of key: the webhook of a
// bot that was connected before, so the pending updates stay.
func (m *Module) reconnect(ctx context.Context, row *ent.Integration, token, key string) error {
	secret, err := m.secretOf(row)
	if err != nil {
		return err
	}
	return m.register(ctx, token, key, secret, false)
}

// telegramRefusal turns a Bot API failure into a refusal of the write: a 401 on the token field,
// any other answer of Telegram in its own words (under id), and an unreachable Telegram as such.
func telegramRefusal(err error, id i18n.ID) error {
	if errors.Is(err, messaging.ErrTelegramUnauthorized) {
		return refuse(fieldToken, i18n.ErrorsIntegrationTelegramTokenRefused, nil)
	}
	if tg, ok := errors.AsType[*messaging.TelegramError](err); ok {
		return refuse(fieldname.Config, id, map[string]any{detailKey: tg.Description})
	}
	return refuse(fieldname.Config, i18n.ErrorsIntegrationTelegramUnreachable, map[string]any{detailKey: err.Error()})
}

// fieldToken is the field a refusal of the bot token is on.
var fieldToken = validation.Nested(fieldname.Config, fieldname.Token)

func tokenFormatError() error {
	return refuse(fieldToken, i18n.ErrorsIntegrationTelegramTokenFormat, nil)
}

// Choosable is the Presets a caller may name on an Integration, by name: every Preset of the
// Instance but one whose params the app generates (the telegram one, fixed to Telegram
// Integrations), which has no param to show. The twilio Preset is listed for its params (a Twilio
// Integration's Auth Token), though only a Twilio Integration takes it.
func (m *Module) Choosable() []*preset.Preset {
	names := m.presets.Names()
	out := make([]*preset.Preset, 0, len(names))
	for _, name := range names {
		if rule, fixed := fixedTo(&name); fixed && rule.params != nil {
			continue
		}
		p, _ := m.presets.Get(name)
		out = append(out, p)
	}
	return out
}

// tokenOf is the token a Telegram config input names, trimmed.
func tokenOf(c *TelegramConfig) string { return strings.TrimSpace(c.Token) }
