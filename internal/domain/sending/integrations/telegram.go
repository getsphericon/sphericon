package integrations

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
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

// telegramTimeout bounds the Bot API calls of one write.
const telegramTimeout = 30 * time.Second

// TelegramConfig is the write side of a Telegram Integration: the bot token. Blank on an update
// keeps the stored token.
type TelegramConfig struct {
	Token        string
	ConnectionID int64
}

// RedactedTelegram is the read side: which bot it is, as getMe said when it was connected.
type RedactedTelegram struct {
	ConnectionID int64
	BotID        int64
	Username     string
}

// telegramSettings are the settings of the telegram adapter: the webhook's secret token, which
// sphericon generates and never shows. rand.Text is base32, within what Telegram takes
// ([A-Za-z0-9_-]).
func telegramSettings() inbound.Settings {
	return inbound.TelegramSettings{Secret: inbound.NewSecret(rand.Text() + rand.Text())}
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
func (m *Module) Bot(ctx context.Context, s *ent.Scoped, row *ent.Integration) (messaging.TelegramBot, error) {
	cfg, err := m.telegramConfigOf(row)
	if err != nil {
		return nil, fmt.Errorf("open the config of integration %d: %w", row.ID, err)
	}
	token, err := m.telegramToken(ctx, s, row.ConnectionID, cfg.Token)
	if err != nil {
		return nil, err
	}
	return m.bot(token)
}

func (m *Module) telegramToken(ctx context.Context, s *ent.Scoped, connectionID *int64, stored string) (string, error) {
	if connectionID != nil {
		return m.accounts.AuthorizeTelegram(ctx, s, *connectionID, false)
	}
	return stored, nil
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
		URL: m.hookURL(key), SecretToken: secret, DropPendingUpdates: drop,
	})
	if err != nil {
		return telegramRefusal(err, i18n.ErrorsIntegrationTelegramWebhookRefused)
	}
	return nil
}

// release removes the webhook of a Telegram Integration's bot, best effort: a failure is logged
// and never blocks the write that let the bot go.
func (m *Module) release(ctx context.Context, s *ent.Scoped, row *ent.Integration) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), telegramTimeout)
	defer cancel()
	if err := m.releaseTelegramWebhook(ctx, s, row); err != nil {
		slog.WarnContext(ctx, "telegram: verify the bot's webhook claim failed", "integration_id", row.ID, "err", err)
	}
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
		identity := botOf(cfg.Token)
		if cfg.BotID != 0 {
			identity = strconv.FormatInt(cfg.BotID, 10)
		}
		if identity == bot {
			return true, nil
		}
	}
	return false, nil
}

// claimTelegram serializes webhook writes across Workspaces that can present the same bot token.
func (m *Module) claimTelegram(ctx context.Context, s *ent.Scoped, id int64, token string) error {
	if err := m.bus.LockIn(ctx, s, telegramClaimKey(token)); err != nil {
		return err
	}
	client, err := m.bus.UnscopedIn(s)
	if err != nil {
		return err
	}
	held, err := m.heldByAnother(ctx, client, id, token)
	if err != nil {
		return err
	}
	if held {
		return validation.ConflictField(fieldToken, "this Telegram bot already has an active integration", i18n.ErrorsIntegrationTelegramClaimed)
	}
	return nil
}

func telegramClaimKey(token string) int64 {
	// Workspace 0 gives the bot lock an Instance-wide namespace.
	return postgres.DestinationKey("provider-webhook", 0, string(providers.Telegram), botOf(token))
}

// botOf is the bot id a token is of: its part before the colon (telegram.ValidToken).
func botOf(token string) string {
	bot, _, _ := strings.Cut(strings.TrimSpace(token), ":")
	return bot
}

// releaseToken removes the webhook of token's bot, best effort.
func (m *Module) releaseToken(ctx context.Context, integrationID int64, token, key string) {
	b, err := m.bot(token)
	if err == nil {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), telegramTimeout)
		defer cancel()
		err = b.DeleteWebhook(ctx, m.hookURL(key))
	}
	if err != nil {
		slog.WarnContext(ctx, "telegram: delete the bot's webhook failed", "integration_id", integrationID, "err", err)
	}
}

// connectTelegram connects the bot of a new Telegram Integration: getMe, then, when it is created
// enabled, setWebhook at the hook of the key with drop_pending_updates (the first connect clears
// what another tool left queued), with the webhook secret of its adapter settings. It returns the config to
// store, with the bot's id and @username, and, for a bot it registered, the release of the
// webhook if the save then fails.
func (m *Module) connectTelegram(ctx context.Context, s *ent.Scoped, c connection) (plaintext []byte, undo func(), err error) {
	defer func() { err = telegramSenderError(err, c.connectionID != nil) }()
	var stored telegram.Config
	if err := json.Unmarshal(c.plaintext, &stored); err != nil {
		return nil, nil, err
	}
	token, err := m.telegramToken(ctx, s, c.connectionID, stored.Token)
	if err != nil {
		return nil, nil, err
	}
	if token == "" || !telegram.ValidToken(token) {
		return nil, nil, tokenFormatError()
	}
	info, err := m.identify(ctx, token)
	if err != nil {
		return nil, nil, err
	}
	if c.enabled {
		if err := m.claimTelegram(ctx, s, 0, token); err != nil {
			return nil, nil, err
		}
		hook, ok := c.settings.(inbound.TelegramSettings)
		if !ok {
			return nil, nil, errors.New("a Telegram Integration is created with the webhook settings the app generated")
		}
		if err := m.register(ctx, token, c.key, hook.Secret.Current, true); err != nil {
			return nil, nil, err
		}
	}
	stored.BotID, stored.Username = info.ID, info.Username
	plaintext, err = json.Marshal(stored)
	if err != nil || !c.enabled {
		return plaintext, nil, err
	}
	return plaintext, func() { m.releaseToken(ctx, 0, token, c.key) }, nil
}

// editTelegram validates an Update of a Telegram Integration and connects its bot as the edit asks,
// before the save commits: a new token must be of the same bot (getMe), and an Integration that
// holds the webhook after the edit registers it again when the token changed or it was just
// enabled, keeping the pending updates. The same token saved again changes nothing, unless Telegram
// refused it at a send: the Owner saves it once the bot works again, and it is checked anew and the
// hold goes. An Integration that lets the webhook go removes it once the save commits.
func (m *Module) editTelegram(ctx context.Context, s *ent.Scoped, row *ent.Integration, in UpdateInput) (configEdit, error) {
	stored, err := m.telegramConfigOf(row)
	if err != nil {
		return configEdit{}, err
	}
	currentToken, err := m.telegramToken(ctx, s, row.ConnectionID, stored.Token)
	if err != nil {
		return configEdit{}, err
	}
	next, token := stored, currentToken
	cfg, configGiven := in.Config.Get()
	if configGiven {
		token, err = m.editedTelegramToken(ctx, s, row, cfg.Telegram, &next, currentToken)
		if err != nil {
			return configEdit{}, err
		}
	}
	connected := configGiven && cfg.Telegram.ConnectionID != 0
	tokenChanged := token != currentToken
	was := holdsWebhook(row.Enabled, row.DiscardedAt)
	will := holdsWebhook(*in.Enabled.Over(&row.Enabled), row.DiscardedAt)
	connect := will && (tokenChanged || !was)
	recheck := configGiven && providerlimit.Refused(row) != nil

	if tokenChanged || connect || recheck || connected {
		info, err := m.identify(ctx, token)
		if err != nil {
			return configEdit{}, telegramSenderError(err, connected)
		}
		if info.ID != stored.BotID {
			return configEdit{}, telegramSenderError(refuse(fieldToken, i18n.ErrorsIntegrationTelegramOtherBot, nil), connected)
		}
		next.Username = info.Username
	}
	if connect {
		if err := m.claimTelegram(ctx, s, row.ID, token); err != nil {
			return configEdit{}, telegramSenderError(err, connected)
		}
		if err := m.reconnect(ctx, row, token, row.IngestKey); err != nil {
			return configEdit{}, telegramSenderError(err, connected)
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
func (m *Module) repointTelegram(ctx context.Context, s *ent.Scoped, row *ent.Integration, key string) (*string, error) {
	if !holdsTelegramWebhook(row) {
		return nil, nil
	}
	cfg, err := m.telegramConfigOf(row)
	if err != nil {
		return nil, err
	}
	token, err := m.telegramToken(ctx, s, row.ConnectionID, cfg.Token)
	if err != nil {
		return nil, err
	}
	if err := m.claimTelegram(ctx, s, row.ID, token); err != nil {
		return nil, err
	}
	return nil, m.reconnect(ctx, row, token, key)
}

// holdsTelegramWebhook reports whether a Telegram Integration holds its bot's webhook: a kept one
// that is enabled.
func holdsTelegramWebhook(row *ent.Integration) bool {
	return holdsWebhook(row.Enabled, row.DiscardedAt)
}

// releaseTelegramWebhook holds the same bot lock as registration until the release finishes.
func (m *Module) releaseTelegramWebhook(ctx context.Context, s *ent.Scoped, row *ent.Integration) error {
	cfg, err := m.telegramConfigOf(row)
	if err != nil {
		slog.WarnContext(ctx, "telegram: open the config to delete the bot's webhook failed", "integration_id", row.ID, "err", err)
		return nil
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		token, err := m.telegramToken(ctx, ts, row.ConnectionID, cfg.Token)
		if err != nil {
			return err
		}
		if err := m.bus.LockIn(ctx, ts, telegramClaimKey(token)); err != nil {
			return err
		}
		client, err := m.bus.UnscopedIn(ts)
		if err != nil {
			return err
		}
		held, err := m.heldByAnother(ctx, client, 0, token)
		if err != nil || held {
			return err
		}
		m.releaseToken(ctx, row.ID, token, row.IngestKey)
		return nil
	})
}

// redactTelegram is the read side of a stored Telegram config: which bot it is, never the token.
func redactTelegram(plaintext []byte) (RedactedConfig, error) {
	var c telegram.Config
	if err := json.Unmarshal(plaintext, &c); err != nil {
		return RedactedConfig{}, err
	}
	return RedactedConfig{Telegram: &RedactedTelegram{BotID: c.BotID, Username: c.Username}}, nil
}

// secretOf is the webhook secret a Telegram Integration's adapter settings hold.
func (m *Module) secretOf(row *ent.Integration) (string, error) {
	settings, err := m.InboundSettings(row)
	if err != nil {
		return "", err
	}
	hook, _ := settings.(inbound.TelegramSettings)
	return hook.Secret.Current, nil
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

// Connected senders choose a Connection in place of submitting a bot token.
func telegramSenderError(err error, connected bool) error {
	if !connected {
		return err
	}
	if refusal, ok := errors.AsType[*validation.RefusalError](err); ok && refusal.Field() == fieldToken {
		return refusal.On(validation.Nested(fieldname.Config, fieldname.ConnectionID))
	}
	return err
}

// fieldToken is the field a refusal of the bot token is on.
var fieldToken = validation.Nested(fieldname.Config, fieldname.Token)

func tokenFormatError() error {
	return refuse(fieldToken, i18n.ErrorsIntegrationTelegramTokenFormat, nil)
}

// tokenOf is the token a Telegram config input names, trimmed.
func tokenOf(c *TelegramConfig) string { return strings.TrimSpace(c.Token) }

func (m *Module) editedTelegramToken(ctx context.Context, s *ent.Scoped, row *ent.Integration, input *TelegramConfig, next *telegram.Config, token string) (string, error) {
	if input == nil {
		return "", refuse(fieldname.Config, i18n.ErrorsIntegrationKindMismatch, nil)
	}
	var err error
	switch {
	case input.ConnectionID != 0:
		token, err = m.accounts.AuthorizeTelegram(ctx, s, input.ConnectionID, false)
		if err != nil {
			return "", err
		}
		next.Token = ""
	case row.ConnectionID != nil:
		return "", refuse(fieldname.Config, i18n.ErrorsIntegrationKindMismatch, nil)
	default:
		if replacement := tokenOf(input); replacement != "" {
			if !telegram.ValidToken(replacement) {
				return "", tokenFormatError()
			}
			next.Token, token = replacement, replacement
		}
	}
	return token, nil
}
