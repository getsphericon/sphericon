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

// hookTimeout bounds the Provider calls of one write.
const hookTimeout = 30 * time.Second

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
	secret     string
	capability integrationv1.Capability
}

// genericKind is the kind of a generic sender of the Provider on the Channel: what the life of a
// sender does differently for a Provider that takes a hook URL, from its manifest and nothing else.
// A Provider the app cannot read the sender's use of is a sender with no hook; a catalog that is
// down, or a manifest that does not parse, is an error the caller sees.
func (m *Module) genericKind(ctx context.Context, provider providers.ID, channel channels.Channel) (providerKind, error) {
	var kind providerKind
	if channel.SetsUpSMSAccount() {
		// An SMS sender claims its number and points the Provider's callbacks at the hook itself
		// (ADR 0308), through the same ConfigureHook operation, with the outcome stored as its
		// Callback setup.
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
	h := hooked{provider: provider, channel: channel, use: use, takes: takes, capability: providercatalog.ContractSenderCapability(channel)}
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

// hookCall holds the inputs for one provider hook operation.
type hookCall struct {
	module              *Module
	sender              hooked
	credentials, values map[string]string
	// version is the settings version of the credentials and values.
	version                  uint32
	action                   integrationv1.HookAction
	key, previousKey, secret string
	discardPending           bool
}

// run asks the Provider to register or release the hook URL of key for a sender with these values
// on the account of these credentials. A refusal of a registration is a refusal of the write.
func (c hookCall) run(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, hookTimeout)
	defer cancel()
	req := &integrationv1.ConfigureHookRequest{
		ProviderId: string(c.sender.provider), SettingsVersion: c.version, Credentials: c.credentials, Settings: c.values,
		Capability: c.sender.capability, Action: c.action, Url: c.module.hookURL(c.key), Secret: c.secret, DiscardPending: c.discardPending,
	}
	if c.previousKey != "" {
		req.PreviousUrl = c.module.hookURL(c.previousKey)
	}
	reply, err := c.module.hooks.ConfigureHook(ctx, req)
	if err != nil || reply == nil || providerexecutor.Busy(reply.GetIssue()) {
		status := c.module.inspectHook(ctx, req)
		if c.action == integrationv1.HookAction_HOOK_ACTION_REGISTER && (status == hookownership.HookOwned || c.previousKey == "") {
			// Keep the sender and its hook URL so the Member can check or repair uncertain setup.
			return nil
		}
		if c.action == integrationv1.HookAction_HOOK_ACTION_RELEASE && (status == hookownership.HookFree || status == hookownership.HookHeld) {
			return nil
		}
		refused := c.sender.refusal(integrationv1.CheckIssue_CHECK_ISSUE_TEMPORARILY_UNAVAILABLE, 0)
		err = providerexecutor.Throttle(reply.GetIssue(), err)
		if _, held := providerexecutor.Postponed(err); held {
			return errors.Join(refused, err)
		}
		return refused
	}
	issue := reply.GetIssue()
	if issue != integrationv1.CheckIssue_CHECK_ISSUE_UNSPECIFIED && issue != integrationv1.CheckIssue_CHECK_ISSUE_UNSUPPORTED {
		return c.sender.refusal(issue, reply.GetErrorCode())
	}
	if c.previousKey != "" && !reply.GetRegistered() {
		return c.sender.refusal(integrationv1.CheckIssue_CHECK_ISSUE_SETUP_REQUIRED, reply.GetErrorCode())
	}
	return nil
}

// refusal words a Provider's answer to a hook call, from its issue and error code alone: the adapter
// reports an issue, never words of its own.
func (h hooked) refusal(issue integrationv1.CheckIssue, code int32) error {
	provider := map[string]any{providerKey: h.use.DisplayName}
	switch issue { //nolint:exhaustive // every other issue is a refusal without a closer name
	case integrationv1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS, integrationv1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED:
		return refuse(validation.Nested(fieldname.Config, fieldname.ConnectionID), i18n.ErrorsIntegrationHookCredentialsRefused, provider)
	case integrationv1.CheckIssue_CHECK_ISSUE_TEMPORARILY_UNAVAILABLE, integrationv1.CheckIssue_CHECK_ISSUE_THROTTLED:
		return refuse(fieldname.Config, i18n.ErrorsIntegrationHookUnreachable, provider)
	}
	if code != 0 {
		return refuse(fieldname.Config, i18n.ErrorsIntegrationHookErrorCode, map[string]any{providerKey: h.use.DisplayName, "Code": code})
	}
	return refuse(fieldname.Config, i18n.ErrorsIntegrationHookRefused, provider)
}

// valuesOf is the values of the sender a sealed or stored generic config holds.
func (m *Module) valuesOf(sealed string) (map[string]string, error) {
	stored, err := secrets.OpenJSON[messaging.GenericSenderConfig](m.cipher, sealed)
	if err != nil {
		return nil, err
	}
	return stored.Values, nil
}

// hookRegistration is a call that pointed the Provider at a sender before the save that stores it,
// kept to take it back if that save does not commit.
type hookRegistration struct {
	call hookCall
	// connectionID is the account the Provider was asked on, 0 for one the save inserts.
	connectionID int64
	// number is the SMS number whose callbacks were set, blank for any other sender.
	number string
}

// stands reports whether the stored sender holds the registered hook anyway: an SMS sender whose
// callbacks are registered for the same number of the same account, any other sender that is
// enabled on that account. A registration that moved a hook the sender held (a rotation) stands for
// its number however the sender is labelled now: an edit that landed meanwhile found the hook moved,
// and stored it as not registered.
func (r *hookRegistration) stands(row *ent.Integration) (bool, error) {
	if row.DiscardedAt != nil || lo.FromPtr(row.ConnectionID) != r.connectionID {
		return false, nil
	}
	if r.number == "" {
		return row.Enabled, nil
	}
	cfg, err := storedGeneric(r.call.module.cipher, row)
	wanted := cfg.CallbackSetup == messaging.CallbacksRegistered || (r.call.previousKey != "" && cfg.Claimed)
	return wanted && cfg.Address == r.number, err
}

// undoHook takes back a registration whose save did not commit, of the sender id (0 for a new one).
// A sender stored as holding the hook keeps it, and a Provider pointed at another key than the
// stored one is pointed back; any other lets it go. A sender that cannot be read is left as it is,
// but for a moved hook, which goes back to the key it came from. A Provider changes only a hook that
// is at the URL it was asked about, so one another route holds stays. It is best effort: a failure
// is logged.
func (m *Module) undoHook(ctx context.Context, s *ent.Scoped, id int64, r *hookRegistration) {
	if r == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	call, keep := m.takeBack(ctx, s, id, r)
	if keep {
		return
	}
	if err := call.run(ctx); err != nil {
		slog.WarnContext(ctx, "take back the sender's hook failed", "provider", call.sender.provider, "err", err)
	}
}

// takeBack is the call that takes the registration r back, or keep when the Provider is left as it is.
func (m *Module) takeBack(ctx context.Context, s *ent.Scoped, id int64, r *hookRegistration) (call hookCall, keep bool) {
	release := r.call
	release.action, release.previousKey, release.secret, release.discardPending = integrationv1.HookAction_HOOK_ACTION_RELEASE, "", "", false
	if id == 0 {
		return release, false
	}
	row, err := m.Get(ctx, s, id)
	stands := false
	if err == nil {
		stands, err = r.stands(row)
	}
	switch {
	case err != nil && !errors.Is(err, ErrNotFound):
		slog.WarnContext(ctx, "read the sender of a refused hook failed", "integration_id", id, "err", err)
		if r.call.previousKey == "" {
			return release, true
		}
		return r.pointAt(r.call.previousKey), false
	case !stands:
		return release, false
	case row.IngestKey == r.call.key:
		return release, true
	}
	return r.pointAt(row.IngestKey), false
}

// pointAt moves the hook the registration set to the URL of key.
func (r *hookRegistration) pointAt(key string) hookCall {
	call := r.call
	call.action, call.key, call.previousKey, call.discardPending = integrationv1.HookAction_HOOK_ACTION_REGISTER, key, r.call.key, false
	return call
}

// register asks the Provider to point the sender's hook as call says and answers what takes it back.
func (c hookCall) register(ctx context.Context, connectionID int64) (*hookRegistration, error) {
	if err := c.run(ctx); err != nil {
		return nil, err
	}
	return &hookRegistration{call: c, connectionID: connectionID}, nil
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
	call := hookCall{
		module: m, sender: h, version: account.Version, credentials: account.SendCredentials(), values: stored.Values,
		action: integrationv1.HookAction_HOOK_ACTION_REGISTER, key: *c.key,
		previousKey: previousKey, secret: c.settings.Values[h.secret], discardPending: previousKey == "",
	}
	return call.register(ctx, account.ID)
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

// releaseKey lets the Provider go of the hook of key. It is best effort: its callers log a failure
// and never block the write that let the sender go.
func (h hooked) releaseKey(ctx context.Context, m *Module, account connections.SMSAccount, values map[string]string, key string) error {
	ctx = context.WithoutCancel(ctx)
	call := hookCall{
		module: m, sender: h, version: account.Version, credentials: account.SendCredentials(), values: values,
		action: integrationv1.HookAction_HOOK_ACTION_RELEASE, key: key,
	}
	return call.run(ctx)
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
	call := hookCall{
		module: m, sender: h, version: account.Version, credentials: account.SendCredentials(), values: values,
		action: integrationv1.HookAction_HOOK_ACTION_REGISTER, key: row.IngestKey, secret: secret,
	}
	return call.register(ctx, account.ID)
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
	call := hookCall{
		module: m, sender: h, version: account.Version, credentials: account.SendCredentials(), values: values,
		action: integrationv1.HookAction_HOOK_ACTION_REGISTER, key: key, previousKey: row.IngestKey, secret: secret,
	}
	return call.register(ctx, account.ID)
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
	err = h.releaseKey(ctx, m, account, values, row.IngestKey)
	if _, held := providerexecutor.Postponed(err); held {
		// The release was not tried: the job that asked for it waits and tries then.
		return err
	}
	if err != nil {
		slog.WarnContext(ctx, "release the sender's hook failed", "provider", h.provider, "err", err)
	}
	return nil
}
