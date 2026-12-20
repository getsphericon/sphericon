package integrations

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A Provider whose adapter takes a hook URL (CAPABILITY_HOOK_SETUP, or an SMS Provider's callback
// setup) is pointed at the sender's hook by one adapter operation, ConfigureHook (ADR 0319). The core
// calls it when a sender is enabled, when it is disabled or deleted, and when its hook key changes;
// what the Provider does with the URL (a bot's webhook, an SMS number's callback) is the adapter's.

// hookTimeout bounds the Provider calls of one write.
const hookTimeout = 30 * time.Second

// hooked is a generic sender of a Provider that registers its hook URL at its side.
type hooked struct {
	provider   providers.ID
	channel    channels.Channel
	use        providercatalog.SenderUse
	takes      []providercatalog.InboundAdapter
	capability integrationv1.Capability
}

// capabilityOf is the Capability whose use a sender of the Channel is.
func capabilityOf(channel channels.Channel) integrationv1.Capability {
	switch channel {
	case channels.Email:
		return integrationv1.Capability_CAPABILITY_EMAIL_SEND
	case channels.SMS:
		return integrationv1.Capability_CAPABILITY_SMS_SEND
	case channels.Telegram:
		return integrationv1.Capability_CAPABILITY_TELEGRAM_BOT
	}
	return integrationv1.Capability_CAPABILITY_UNSPECIFIED
}

// genericKind is the kind of a generic sender of the Provider on the Channel: what the life of a
// sender does differently for a Provider that takes a hook URL, from its manifest and nothing else.
func (m *Module) genericKind(ctx context.Context, provider providers.ID, channel channels.Channel) providerKind {
	kind, err := kindOf(providers.Generic)
	if err != nil {
		return kind
	}
	if channel.SetsUpSMSAccount() {
		// An SMS sender claims its number and points the Provider's callbacks at the hook itself
		// (ADR 0308), with the outcome stored as its Callback setup, not through ConfigureHook.
		return kind
	}
	use, err := m.providerCatalog.SenderUse(ctx, provider, channel)
	if err != nil || !use.Setup.HookSetup {
		return kind
	}
	takes, err := m.takes(ctx, provider)
	if err != nil {
		return kind
	}
	h := hooked{provider: provider, channel: channel, use: use, takes: takes, capability: capabilityOf(channel)}
	kind.adapters = h.adapterRule()
	kind.perSecond = use.SendPerSecond
	kind.hook = &hookLink{
		connect: func(m *Module, ctx context.Context, s *ent.Scoped, c connection) ([]byte, func(), error) {
			return h.connect(ctx, m, s, c)
		},
		edit: func(m *Module, ctx context.Context, s *ent.Scoped, row *ent.Integration, in UpdateInput) (configEdit, error) {
			return h.edit(ctx, m, s, row, in)
		},
	}
	kind.repoint = func(m *Module, ctx context.Context, s *ent.Scoped, row *ent.Integration, key string) (*string, error) {
		return h.repoint(ctx, m, s, row, key)
	}
	kind.held = &heldHook{holds: holdsHook, release: func(m *Module, ctx context.Context, s *ent.Scoped, row *ent.Integration) error {
		return h.release(ctx, m, s, row)
	}}
	return kind
}

// kindOfRow is the kind of the sender row: its typed kind, or for a generic sender what its
// Provider's manifest makes of it.
func (m *Module) kindOfRow(ctx context.Context, row *ent.Integration) (providerKind, error) {
	kind, err := kindOf(row.Provider)
	if err != nil || row.Provider != providers.Generic {
		return kind, err
	}
	cfg, err := m.Redact(row)
	if err != nil {
		return providerKind{}, err
	}
	return m.genericKind(ctx, cfg.Generic.ProviderID, row.Channel), nil
}

// HoldsWebhook reports whether the Integration holds its Provider's side of its hook, which its
// deletion lets go of: a kept, enabled sender of a Provider that registers hook URLs. Deleting one
// queues the release of the hook (ReleaseWebhookArgs).
func (m *Module) HoldsWebhook(ctx context.Context, row *ent.Integration) bool {
	if !holdsHook(row) {
		return false
	}
	kind, err := m.kindOfRow(ctx, row)
	return err == nil && kind.held != nil
}

// holdsHook reports whether an Integration in this state holds its sender's hook: enabled and kept,
// with an account to hold it at.
func holdsHook(row *ent.Integration) bool {
	return row.ConnectionID != nil && holdsWebhook(row.Enabled, row.DiscardedAt)
}

// holdsWebhook reports whether an Integration in this state holds its hook: enabled and kept.
func holdsWebhook(enabled bool, archivedAt *time.Time) bool { return enabled && archivedAt == nil }

// ReleaseWebhook lets the Provider go of the hook of a deleted Integration, best effort: a refusal
// is logged and not retried. It is the work of the job ReleaseWebhookArgs, queued by the deletion;
// id is the Integration the job names, read here in s (one erased since is nothing to release). A
// Provider releases only a hook that still points at this Integration's URL, so a sender connected
// again since keeps its own.
func (m *Module) ReleaseWebhook(ctx context.Context, s *ent.Scoped, id int64) error {
	row, err := m.Get(ctx, s, id)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if row.DiscardedAt == nil {
		return nil
	}
	kind, err := m.kindOfRow(ctx, row)
	if err != nil || kind.held == nil {
		return err
	}
	return kind.held.release(m, ctx, s, row)
}

// adapterRule is the rule of a Provider that points itself at the hook: it reads with its one
// Inbound adapter, whose secrets the app generates, so a person never keeps one.
func (h hooked) adapterRule() adapterRule { return hookedAdapterRule(h.takes) }

// hookedAdapterRule is adapterRule for the adapters a Provider's manifest lists.
func hookedAdapterRule(takes []providercatalog.InboundAdapter) adapterRule {
	if len(takes) != 1 {
		return adapterRule{}
	}
	schema, err := takes[0].Schema()
	if err != nil {
		return adapterRule{}
	}
	name := inboundadapter.Adapter(takes[0].Name)
	return adapterRule{fixed: name, generate: func() inbound.Input {
		values := map[string]string{}
		for field := range schema.Properties {
			if schema.IsSecret(field) {
				// rand.Text is base32: letters and digits, which every provider that echoes a secret takes.
				values[field] = rand.Text() + rand.Text()
			}
		}
		return inbound.Input{Adapter: name, Values: values}
	}}
}

// secretField is the field of the Provider's adapter that holds the secret it sends back with each
// callback: the first secret of the adapter's schema, blank when it has none.
func (h hooked) secretField() string {
	if len(h.takes) != 1 {
		return ""
	}
	schema, err := h.takes[0].Schema()
	if err != nil {
		return ""
	}
	for _, field := range slices.Sorted(func(yield func(string) bool) {
		for name := range schema.Properties {
			if !yield(name) {
				return
			}
		}
	}) {
		if schema.IsSecret(field) {
			return field
		}
	}
	return ""
}

// hookAction is what a hook call asks the Provider to do with the URL.
type hookAction = integrationv1.HookAction

// call asks the Provider to register or release the hook URL of key for a sender with these values
// on the account of these credentials. A refusal of a registration is a refusal of the write.
func (h hooked) call(ctx context.Context, m *Module, creds, values map[string]string, action hookAction, key, secret string, discard bool) error {
	if m.hooks == nil {
		return messaging.ErrNoProvider
	}
	ctx, cancel := context.WithTimeout(ctx, hookTimeout)
	defer cancel()
	reply, err := m.hooks.ConfigureHook(ctx, &integrationv1.ConfigureHookRequest{
		ProviderId: string(h.provider), SettingsVersion: h.use.Setup.Version, Credentials: creds, Settings: values,
		Capability: h.capability, Action: action, Url: m.hookURL(key), Secret: secret, DiscardPending: discard,
	})
	if err != nil {
		return h.refusal(integrationv1.CheckIssue_CHECK_ISSUE_TEMPORARILY_UNAVAILABLE, 0)
	}
	if issue := reply.GetIssue(); issue != integrationv1.CheckIssue_CHECK_ISSUE_UNSPECIFIED && issue != integrationv1.CheckIssue_CHECK_ISSUE_UNSUPPORTED {
		return h.refusal(issue, reply.GetErrorCode())
	}
	// An adapter with nothing to register for this sender leaves its URL to be pasted.
	return nil
}

// refusal words a Provider's answer to a hook call, from its issue and error code alone: the adapter
// reports an issue, never words of its own.
func (h hooked) refusal(issue integrationv1.CheckIssue, code int32) error {
	provider := map[string]any{providerKey: h.use.DisplayName}
	switch issue { //nolint:exhaustive // every other issue is a refusal without a closer name
	case integrationv1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS, integrationv1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED:
		return refuse(validation.Nested(fieldname.Config, fieldname.ConnectionID), i18n.ErrorsIntegrationHookCredentialsRefused, provider)
	case integrationv1.CheckIssue_CHECK_ISSUE_TEMPORARILY_UNAVAILABLE:
		return refuse(fieldname.Config, i18n.ErrorsIntegrationHookUnreachable, provider)
	}
	if code != 0 {
		return refuse(fieldname.Config, i18n.ErrorsIntegrationHookErrorCode, map[string]any{providerKey: h.use.DisplayName, "Code": code})
	}
	return refuse(fieldname.Config, i18n.ErrorsIntegrationHookRefused, provider)
}

// valuesOf is the values of the sender a sealed or stored generic config holds.
func (m *Module) valuesOf(sealed string) (map[string]string, error) {
	plaintext, err := m.cipher.Decrypt(sealed)
	if err != nil {
		return nil, err
	}
	var stored genericStored
	if err := json.Unmarshal(plaintext, &stored); err != nil {
		return nil, err
	}
	return stored.Values, nil
}

// connect registers the hook of a new sender that is created enabled, before the save commits, and
// answers what undoes it if the save then fails. The first connect of a sender clears what the
// Provider queued for it before, so a stale update is never read as news.
func (h hooked) connect(ctx context.Context, m *Module, s *ent.Scoped, c connection) (plaintext []byte, undo func(), err error) {
	if !c.enabled || c.connectionID == nil {
		return c.plaintext, nil, nil
	}
	account, err := m.accounts.Authorization(ctx, s, *c.connectionID, false)
	if err != nil {
		return nil, nil, err
	}
	var stored genericStored
	if err := json.Unmarshal(c.plaintext, &stored); err != nil {
		return nil, nil, err
	}
	secret := c.settings.Values[h.secretField()]
	if err := h.call(ctx, m, account.Settings, stored.Values, integrationv1.HookAction_HOOK_ACTION_REGISTER, *c.key, secret, true); err != nil {
		return nil, nil, err
	}
	return c.plaintext, func() { h.releaseKey(ctx, m, account.Settings, stored.Values, *c.key) }, nil
}

// releaseKey lets the Provider go of the hook of key, best effort: a failure is logged and never
// blocks the write that let the sender go.
func (h hooked) releaseKey(ctx context.Context, m *Module, creds, values map[string]string, key string) {
	ctx = context.WithoutCancel(ctx)
	if err := h.call(ctx, m, creds, values, integrationv1.HookAction_HOOK_ACTION_RELEASE, key, "", false); err != nil {
		slog.WarnContext(ctx, "release the sender's hook failed", "provider", h.provider, "err", err)
	}
}

// edit validates an Update of the sender's config and connects its Provider as the edit asks, before
// the save commits: a sender that holds its hook after the edit registers it again when it was just
// enabled or moved to another account, keeping what is pending. One that lets the hook go releases it
// once the save commits.
func (h hooked) edit(ctx context.Context, m *Module, s *ent.Scoped, row *ent.Integration, in UpdateInput) (configEdit, error) {
	sealed, err := m.sealEditedConfig(ctx, s, row, in.Config.Ptr())
	if err != nil {
		return configEdit{}, err
	}
	was := holdsHook(row)
	will := holdsWebhook(*in.Enabled.Over(&row.Enabled), row.DiscardedAt) && row.ConnectionID != nil
	connectionID := row.ConnectionID
	if cfg, ok := in.Config.Get(); ok && cfg.Generic != nil && cfg.Generic.ConnectionID != nil {
		connectionID = cfg.Generic.ConnectionID
	}
	moved := connectionID != nil && (row.ConnectionID == nil || *connectionID != *row.ConnectionID)
	out := configEdit{sealed: sealed}
	if will && (!was || moved) {
		if err := h.reconnect(ctx, m, s, row, connectionID, sealed); err != nil {
			return configEdit{}, err
		}
		out.connected = true
	}
	if was && !will {
		out.afterCommit = func(ctx context.Context, s *ent.Scoped, _ *ent.Integration) {
			if err := h.release(ctx, m, s, row); err != nil {
				slog.WarnContext(ctx, "release the sender's hook failed", "integration_id", row.ID, "err", err)
			}
		}
	}
	return out, nil
}

// reconnect registers the sender's hook at the Provider with the values it holds after the edit.
func (h hooked) reconnect(ctx context.Context, m *Module, s *ent.Scoped, row *ent.Integration, connectionID *int64, sealed *string) error {
	account, err := m.accounts.Authorization(ctx, s, *connectionID, false)
	if err != nil {
		return err
	}
	values, err := m.valuesOf(cmpSealed(sealed, row.ConfigEncrypted))
	if err != nil {
		return err
	}
	secret, err := m.hookSecret(row, h.secretField())
	if err != nil {
		return err
	}
	return h.call(ctx, m, account.Settings, values, integrationv1.HookAction_HOOK_ACTION_REGISTER, row.IngestKey, secret, false)
}

func cmpSealed(sealed *string, stored string) string {
	if sealed != nil {
		return *sealed
	}
	return stored
}

// hookSecret is the secret the sender's adapter settings hold in field.
func (m *Module) hookSecret(row *ent.Integration, field string) (string, error) {
	if field == "" {
		return "", nil
	}
	settings, err := m.InboundSettings(row)
	if err != nil {
		return "", err
	}
	return settings.Secrets[field].Current, nil
}

// repoint registers the hook of a sender that holds it at the URL of a new key, keeping what is
// pending; the Provider's refusal refuses the new key. The config stays as it is.
func (h hooked) repoint(ctx context.Context, m *Module, s *ent.Scoped, row *ent.Integration, key string) (*string, error) {
	if !holdsHook(row) {
		return nil, nil
	}
	account, err := m.accounts.Authorization(ctx, s, *row.ConnectionID, false)
	if err != nil {
		return nil, err
	}
	values, err := m.valuesOf(row.ConfigEncrypted)
	if err != nil {
		return nil, err
	}
	secret, err := m.hookSecret(row, h.secretField())
	if err != nil {
		return nil, err
	}
	return nil, h.call(ctx, m, account.Settings, values, integrationv1.HookAction_HOOK_ACTION_REGISTER, key, secret, false)
}

// release lets the Provider go of the hook of a sender that is no longer kept or enabled.
func (h hooked) release(ctx context.Context, m *Module, s *ent.Scoped, row *ent.Integration) error {
	if row.ConnectionID == nil {
		return nil
	}
	ctx = context.WithoutCancel(ctx)
	account, err := m.accounts.Authorization(ctx, s, *row.ConnectionID, false)
	if err != nil {
		slog.WarnContext(ctx, "open the account to release the sender's hook failed", "integration_id", row.ID, "err", err)
		return nil
	}
	values, err := m.valuesOf(row.ConfigEncrypted)
	if err != nil {
		return fmt.Errorf("open the config of integration %d: %w", row.ID, err)
	}
	h.releaseKey(ctx, m, account.Settings, values, row.IngestKey)
	return nil
}
