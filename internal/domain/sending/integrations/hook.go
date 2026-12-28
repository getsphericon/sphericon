package integrations

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerhook"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/hookownership"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A Provider whose adapter takes a hook URL (CAPABILITY_HOOK_SETUP, or an SMS Provider's callback
// setup) is pointed at the sender's hook by one adapter operation, ConfigureHook (ADR 0319). The core
// calls it when a sender is enabled, when it is disabled or deleted, and when its hook key changes;
// what the Provider does with the URL (a bot's webhook, an SMS number's callback) is the adapter's.

// The Provider is asked about a hook before the save takes the Workspace lock, so no transaction
// waits for its answer. The save compares what it was asked about under the lock
// (requireStillAsked), and one that does not commit takes the registration back (undoHook).

// hooked is a generic sender of a Provider that registers its hook URL at its side.
type hooked struct {
	provider providers.ID
	channel  channels.Channel
	use      providercatalog.SenderUse
	takes    []providercatalog.InboundAdapter
	// secret is the field of its adapter that holds the secret the Provider echoes (secretFieldOf).
	secret string
}

// genericKind is the kind of a generic sender of the Provider on the Channel: what the life of a
// sender does differently for a Provider that takes a hook URL, from its manifest and nothing else.
// A Provider the app cannot read the sender's use of is a sender with no hook; a catalog that is
// down, or a manifest that does not parse, is an error the caller sees.
func (m *Module) genericKind(ctx context.Context, provider providers.ID, channel channels.Channel) (providerKind, error) {
	var kind providerKind
	if channel.KeepsCallbackSetup() {
		// A phone number's callbacks are pointed at its hook by the number (ADR 0308), through the
		// same ConfigureHook operation, with the outcome stored as its Callback setup.
		return kind, nil
	}
	use, err := m.providerCatalog.SenderUse(ctx, provider, channel)
	if errors.Is(err, providercatalog.ErrSetupUnsupported) || (err == nil && !use.Setup.HookSetup) {
		return kind, nil
	}
	if err != nil {
		return providerKind{}, err
	}
	takes, err := m.takes(ctx, provider)
	if err != nil {
		return providerKind{}, err
	}
	h := hooked{provider: provider, channel: channel, use: use, takes: takes}
	if kind.adapters, err = hookedAdapterRule(takes); err != nil {
		return providerKind{}, err
	}
	if h.secret, err = secretFieldOf(takes); err != nil {
		return providerKind{}, err
	}
	kind.perSecond = use.SendPerSecond
	kind.hooked = &h
	return kind, nil
}

// kindOfRow is the kind of the sender row: what its Provider's manifest makes of it.
func (m *Module) kindOfRow(ctx context.Context, row *ent.Integration) (providerKind, error) {
	provider, err := providerOf(m.cipher, row)
	if err != nil {
		return providerKind{}, err
	}
	return m.genericKind(ctx, provider, row.Channel)
}

// HoldsWebhook reports whether the Integration holds its Provider's side of its hook, which its
// deletion lets go of: a kept, enabled sender of a Provider that registers hook URLs. Deleting one
// queues the release of the hook (ReleaseWebhookArgs).
func (m *Module) HoldsWebhook(ctx context.Context, row *ent.Integration) (bool, error) {
	if !holdsHook(row) {
		return false, nil
	}
	kind, err := m.kindOfRow(ctx, row)
	return err == nil && kind.hooked != nil, err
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
	if err != nil || kind.hooked == nil {
		return err
	}
	return kind.hooked.release(ctx, m, s, row)
}

// hookedAdapterRule is the rule of a Provider that points itself at the hook: it reads with its one
// Inbound adapter, whose secrets the app generates, so a person never keeps one. A Provider whose
// manifest lists any other number of adapters leaves the choice to the caller.
func hookedAdapterRule(takes []providercatalog.InboundAdapter) (adapterRule, error) {
	if len(takes) != 1 {
		return adapterRule{}, nil
	}
	schema, err := takes[0].Schema()
	if err != nil {
		return adapterRule{}, err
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
	}}, nil
}

// secretFieldOf is the field of the Provider's adapter that holds the secret it sends back with each
// callback: the first secret of the adapter's schema, blank when it has none or the Provider lists
// more than one adapter.
func secretFieldOf(takes []providercatalog.InboundAdapter) (string, error) {
	if len(takes) != 1 {
		return "", nil
	}
	schema, err := takes[0].Schema()
	if err != nil {
		return "", err
	}
	for _, field := range slices.Sorted(maps.Keys(schema.Properties)) {
		if schema.IsSecret(field) {
			return field, nil
		}
	}
	return "", nil
}

// hookOf is the callback address of a sender with these values on the account, at the hook of key.
func (m *Module) hookOf(account connections.SMSAccount, channel channels.Channel, values map[string]string, key string) providerhook.Hook {
	return providerhook.Hook{
		Provider: account.Provider, Version: account.Version, Credentials: account.SendCredentials(), Values: values,
		Capability: providercatalog.ContractSenderCapability(channel), URL: m.hookURL(key),
	}
}

// providerKey is the display name in a refusal of the Provider.
const providerKey = "Provider"

// hookRefusal words a callback address the Provider displayName did not set, from the error of the
// call, nil when the Provider plainly said it did not: an adapter reports an issue and no words of its
// own. One that did not answer keeps its error, which says how long to wait.
func hookRefusal(displayName string, err error) error {
	provider := map[string]any{providerKey: displayName}
	if errors.Is(err, providerhook.ErrUnanswered) {
		return errors.Join(refuse(fieldname.Config, i18n.ErrorsIntegrationHookUnreachable, provider), err)
	}
	issue := refusedIssue(err)
	switch issue.GetKind() { //nolint:exhaustive // every other issue is a refusal without a closer name
	case integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, integrationv1.IssueKind_ISSUE_KIND_PERMISSION_DENIED:
		return refuse(validation.Nested(fieldname.Config, fieldname.ConnectionID), i18n.ErrorsIntegrationHookCredentialsRefused, provider)
	}
	if code := issue.GetErrorCode(); code != 0 {
		return refuse(fieldname.Config, i18n.ErrorsIntegrationHookErrorCode, map[string]any{providerKey: displayName, "Code": code})
	}
	return refuse(fieldname.Config, i18n.ErrorsIntegrationHookRefused, provider)
}

// refusedIssue is the issue a Provider refused a callback address with, nil when it did not refuse.
func refusedIssue(err error) *integrationv1.Issue {
	if refused, ok := errors.AsType[*providerhook.RefusedError](err); ok {
		return refused.Issue
	}
	return nil
}

// valuesOf is the values of the sender a sealed or stored generic config holds.
func (m *Module) valuesOf(sealed string) (map[string]string, error) {
	stored, err := secrets.OpenJSON[messaging.GenericSenderConfig](m.cipher, sealed)
	if err != nil {
		return nil, err
	}
	return stored.Values, nil
}

// hookRegistration is an address the Provider was pointed at before the save that stores its sender,
// kept to take it back if that save does not commit.
type hookRegistration struct {
	hook providerhook.Hook
	// connectionID is the account the Provider was asked on, 0 for one the save inserts.
	connectionID int64
	// number is the phone number whose callbacks were set, blank for any other sender.
	number string
}

// stands reports whether the stored sender holds the registered hook anyway: a phone number whose
// callbacks are registered for the same number of the same account, any other sender that is
// enabled on that account. A registration that moved a hook the sender held (a rotation) stands for
// its number however the sender is labelled now: an edit that landed meanwhile found the hook moved,
// and stored it as not registered.
func (r *hookRegistration) stands(cipher *secrets.Cipher, row *ent.Integration) (bool, error) {
	if row.DiscardedAt != nil || lo.FromPtr(row.ConnectionID) != r.connectionID {
		return false, nil
	}
	if r.number == "" {
		return row.Enabled, nil
	}
	cfg, err := storedGeneric(cipher, row)
	wanted := cfg.CallbackSetup == messaging.CallbacksRegistered || (r.hook.PreviousURL != "" && cfg.Claimed)
	return wanted && cfg.Address == r.number, err
}

// undoHook takes back a registration whose save did not commit, of the sender id (0 for a new one):
// the Provider is pointed at the address the stored sender holds, or let go when it holds none. A
// Provider changes only a hook that is at the URL it was asked about, so one another route holds
// stays. It is best effort: a failure is logged.
func (m *Module) undoHook(ctx context.Context, s *ent.Scoped, id int64, r *hookRegistration) {
	if r == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	hook, want, done := r.hook, m.heldURL(ctx, s, id, r), hookownership.HookFree
	var holds hookownership.HookOwnership
	var err error
	switch want {
	case r.hook.URL:
		return
	case "":
		holds, err = m.hooks.Release(ctx, hook)
	default:
		hook.URL, hook.PreviousURL, hook.DiscardPending, done = want, r.hook.URL, false, hookownership.HookOwned
		holds, err = m.hooks.Set(ctx, hook)
	}
	if err != nil || holds != done {
		slog.WarnContext(ctx, "take back the sender's hook failed", "provider", hook.Provider, "ownership", holds, "err", err)
	}
}

// heldURL is the address the sender id holds as it is stored, beside the registration r that was not
// saved; empty when it holds none. A sender that cannot be read keeps what it had: the address it was
// moved from, or the new one.
func (m *Module) heldURL(ctx context.Context, s *ent.Scoped, id int64, r *hookRegistration) string {
	if id == 0 {
		return ""
	}
	row, err := m.Get(ctx, s, id)
	stands := false
	if err == nil {
		stands, err = r.stands(m.cipher, row)
	}
	switch {
	case err != nil && !errors.Is(err, ErrNotFound):
		slog.WarnContext(ctx, "read the sender of a refused hook failed", "integration_id", id, "err", err)
		return cmp.Or(r.hook.PreviousURL, r.hook.URL)
	case !stands:
		return ""
	}
	return m.hookURL(row.IngestKey)
}

// register points the Provider at the sender's hook and answers what takes it back. Only a refusal
// refuses a first registration: after any other answer the sender is kept, for the Member to check
// and repair. A hook that moves is moved, or the write is refused.
func (h hooked) register(ctx context.Context, m *Module, account connections.SMSAccount, hook providerhook.Hook) (*hookRegistration, error) {
	holds, err := m.hooks.Set(ctx, hook)
	if holds != hookownership.HookOwned && (hook.PreviousURL != "" || refusedIssue(err) != nil) {
		return nil, hookRefusal(h.use.DisplayName, err)
	}
	return &hookRegistration{hook: hook, connectionID: account.ID}, nil
}

// connect registers the hook of a new sender that is created enabled, on the account it is saved
// with. The first connect of a sender clears what the Provider queued for it before, so a stale
// update is never read as news.
func (h hooked) connect(ctx context.Context, m *Module, s *ent.Scoped, account connections.SMSAccount, c connection) (*hookRegistration, error) {
	var stored messaging.GenericSenderConfig
	if err := json.Unmarshal(c.plaintext, &stored); err != nil {
		return nil, err
	}
	var previousKey string
	if c.connectionID != nil {
		var err error
		if previousKey, err = h.previousHookKey(ctx, s, *c.connectionID); err != nil {
			return nil, err
		}
	}
	hook := m.hookOf(account, h.channel, stored.Values, *c.key)
	hook.Secret, hook.DiscardPending = c.settings.Values[h.secret], previousKey == ""
	if previousKey != "" {
		hook.PreviousURL = m.hookURL(previousKey)
	}
	return h.register(ctx, m, account, hook)
}

// previousHookKey allows an account with one sender to replace its own archived
// hook before the release job runs. The adapter must still match the exact URL.
func (h hooked) previousHookKey(ctx context.Context, s *ent.Scoped, accountID int64) (string, error) {
	if h.use.Setup.SendersPerAccount != providercatalog.SendersOne {
		return "", nil
	}
	row, err := s.Integration().QueryWithDiscarded().Where(
		integration.ConnectionID(accountID), integration.ChannelEQ(h.channel), integration.DiscardedAtNotNil(), integration.Enabled(true),
	).Order(ent.Desc(integration.FieldDiscardedAt), ent.Desc(integration.FieldID)).Select(integration.FieldIngestKey).First(ctx)
	if ent.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return row.IngestKey, nil
}

// connects reports whether the edit leaves a sender that must register its hook again: it holds the
// hook after the edit, and was just enabled or moved to another account.
func (h hooked) connects(row *ent.Integration, in UpdateInput) (connectionID *int64, moved, connects bool) {
	connectionID = cmp.Or(senderConnection(in.Config.Ptr()), row.ConnectionID)
	moved = connectionID != nil && (row.ConnectionID == nil || *connectionID != *row.ConnectionID)
	return connectionID, moved, holdsAfter(row, in) && (!holdsHook(row) || moved)
}

// holdsAfter reports whether the sender holds its hook once the edit is saved.
func holdsAfter(row *ent.Integration, in UpdateInput) bool {
	return holdsWebhook(in.Enabled.Or(row.Enabled), row.DiscardedAt) && row.ConnectionID != nil
}

// edit is what an Update of the sender does to its hook beside the save: connected says that the
// Provider was asked to register it before the lock, which the sender as it now stands must still
// call for. One that lets the hook go releases it once the save commits.
func (h hooked) edit(m *Module, row *ent.Integration, in UpdateInput, sealed *string, connected bool) (configEdit, error) {
	_, moved, connects := h.connects(row, in)
	if connects != connected {
		return configEdit{}, ErrRevisionChanged
	}
	out := configEdit{sealed: sealed, connected: connected}
	if holdsHook(row) && (!holdsAfter(row, in) || moved) {
		out.afterCommit = func(ctx context.Context, s *ent.Scoped, _ *ent.Integration) {
			if err := h.release(ctx, m, s, row); err != nil {
				slog.WarnContext(ctx, "release the sender's hook failed", "integration_id", row.ID, "err", err)
			}
		}
	}
	return out, nil
}

// reconnect registers the sender's hook at the Provider with the values it holds after the edit.
func (h hooked) reconnect(ctx context.Context, m *Module, s *ent.Scoped, row *ent.Integration, connectionID *int64, sealed *string) (*hookRegistration, error) {
	account, err := m.connections.Authorize(ctx, s, *connectionID, false)
	if err != nil {
		return nil, err
	}
	values, err := m.valuesOf(lo.FromPtrOr(sealed, row.ConfigEncrypted))
	if err != nil {
		return nil, err
	}
	secret, err := m.hookSecret(row, h.secret)
	if err != nil {
		return nil, err
	}
	hook := m.hookOf(account, h.channel, values, row.IngestKey)
	hook.Secret = secret
	return h.register(ctx, m, account, hook)
}

// hookSecret is the secret the sender's adapter settings hold in field.
func (m *Module) hookSecret(row *ent.Integration, field string) (string, error) {
	if field == "" {
		return "", nil
	}
	settings, err := inboundSettings(m.cipher, row)
	if err != nil {
		return "", err
	}
	return settings.Secrets[field].Current, nil
}

// repoint registers the hook of a sender that holds it at the URL of a new key, keeping what is
// pending; the Provider's refusal refuses the new key. The config stays as it is.
func (h hooked) repoint(ctx context.Context, m *Module, s *ent.Scoped, row *ent.Integration, key string) (*hookRegistration, error) {
	if !holdsHook(row) {
		return nil, nil
	}
	account, err := m.connections.Authorize(ctx, s, *row.ConnectionID, false)
	if err != nil {
		return nil, err
	}
	values, err := m.valuesOf(row.ConfigEncrypted)
	if err != nil {
		return nil, err
	}
	secret, err := m.hookSecret(row, h.secret)
	if err != nil {
		return nil, err
	}
	hook := m.hookOf(account, h.channel, values, key)
	hook.Secret, hook.PreviousURL = secret, m.hookURL(row.IngestKey)
	return h.register(ctx, m, account, hook)
}

// release lets the Provider go of the hook of a sender that is no longer kept or enabled.
func (h hooked) release(ctx context.Context, m *Module, s *ent.Scoped, row *ent.Integration) error {
	if row.ConnectionID == nil {
		return nil
	}
	ctx = context.WithoutCancel(ctx)
	account, err := m.connections.Authorize(ctx, s, *row.ConnectionID, false)
	if err != nil {
		slog.WarnContext(ctx, "open the account to release the sender's hook failed", "integration_id", row.ID, "err", err)
		return nil
	}
	values, err := m.valuesOf(row.ConfigEncrypted)
	if err != nil {
		return fmt.Errorf("open the config of integration %d: %w", row.ID, err)
	}
	_, err = m.hooks.Release(ctx, m.hookOf(account, h.channel, values, row.IngestKey))
	if _, held := providerexecutor.Postponed(err); held {
		// The release was not tried: the job that asked for it waits and tries then.
		return err
	}
	if err != nil {
		slog.WarnContext(ctx, "release the sender's hook failed", "provider", h.provider, "err", err)
	}
	return nil
}
