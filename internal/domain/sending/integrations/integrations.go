// Package integrations is the domain module of a Workspace's sending-provider Integrations:
// config validation, credential sealing, the default-per-channel rule, the provider's send quota
// stored on the row and the View every surface answers with (the redacted config and Inbound adapter, the
// hook URL and the Provider limit). /site and /api only map it, so the two surfaces cannot diverge
// on how a credential is stored, what is refused or what is shown. Deleting one is the use case
// internal/usecase/integrationdeletion, which checks its Live use first (ADR 0102).
//
// Handlers hand in a *ent.Scoped and domain-typed input (not their DTOs) and get back
// the View or a domain error: a validation refusal (a 400), ErrDefaultConflict (a 409), or
// ErrNotFound for an unknown id.
package integrations

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	providerexec "github.com/getsphericon/integrations"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/ses"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smtp"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram"
	"github.com/getsphericon/sphericon/internal/infra/messaging/vonagesms"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/integrationbounds"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/workspacebounds"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// detailKey is the template value that carries a provider's own words into a refusal.
const detailKey = "Detail"

// Live matches the Integrations a Workspace sends through: the enabled ones among those its scope's
// Query keeps (a deleted one is discarded, ADR 0049). It is the one definition of a live
// Integration, which Needs attention and the analytics read.
func Live() predicate.Integration {
	return integration.And(integration.Enabled(true), integration.Or(
		integration.ConnectionIDIsNil(),
		integration.HasConnectionWith(entconnection.Paused(false), entconnection.DiscardedAtIsNil()),
	))
}

// ErrDefaultConflict means another default Integration already exists for the channel.
var ErrDefaultConflict = validation.ConflictField(fieldname.IsDefault, "a default provider already exists for this channel", i18n.ErrorsIntegrationDefaultConflict)

// ErrNotFound means there is no such Integration in this Workspace.
var ErrNotFound = validation.NotFound("integrations: integration not found", i18n.ErrorsIntegrationNotFound)

// ErrRevisionChanged means the edit was made on a revision the Integration has moved past (ADR
// 0119): someone saved it since the client read it. A provider's reading of it lives beside it
// (ADR 0168) and does not move it. Nothing is written.
var ErrRevisionChanged = validation.Conflict("integrations: integration changed since it was read", i18n.ErrorsIntegrationRevisionChanged).Coded(validation.CodeRevisionChanged)

// ErrOneInbox means the Workspace already keeps a Test inbox: it has at most one (ADR 0058).
var ErrOneInbox = validation.Conflict("a workspace has at most one Test inbox", i18n.ErrorsIntegrationOneInbox)

// The unique constraints of the Integrations (ADR 0106): one default per channel and one kept
// Test inbox per Workspace are refused; the ingest key is random.
var constraints = db.Declare(
	db.Refusal("integration_workspace_id_channel", ErrDefaultConflict),
	db.Refusal("integrations_one_inbox_per_workspace", ErrOneInbox),
	db.Fault("integrations_ingest_key_key", "an ingest key is random (credentials.GenerateIngestKey)"),
	db.Fault("integration_provider_state_integration_id_key", "a provider state is made once, with its Integration (Create)"),
)

var errUnknownProvider = errors.New("unsupported provider")

// RefreshQuotaArgs is the job that reads one Integration's provider send quota (ADR 0023); the
// job runner works it (internal/jobs).
type RefreshQuotaArgs struct {
	jobkind.Workspace

	IntegrationID int64 `json:"integration_id"`
}

// Kind is the job's kind in the queue.
func (RefreshQuotaArgs) Kind() string { return "integration_quota_refresh" }

// ReleaseWebhookArgs is the job that lets the bot of a deleted Telegram Integration go of its
// webhook (ReleaseWebhook), queued in the deletion's transaction (ADR 0145) so that it runs iff
// the deletion commits; the job runner works it (internal/jobs).
type ReleaseWebhookArgs struct {
	jobkind.Workspace

	IntegrationID int64 `json:"integration_id"`
}

// Kind is the job's kind in the queue.
func (ReleaseWebhookArgs) Kind() string { return "integration_webhook_release" }

// Module holds the shared collaborators; it is stateless otherwise.
type Module struct {
	bus             *events.Bus
	cipher          *secrets.Cipher
	catalog         *messaging.Catalog
	providerCatalog *providercatalog.Module
	accounts        *connections.Module
	smsCallbacks    providerexec.SMSCallbackConfigurer
	// adapters are the Inbound adapters the Instance has built in (ADR 0254).
	adapters *inbound.Registry
	appURL   origin.Origin
	confirm  Confirmer
	chats    *bindings.Chats
	limits   *providerlimit.Module
	now      func() time.Time
}

// New builds the module. adapters is the Instance's Inbound adapters, appURL the public origin the
// hook URLs are built from, confirm performs an adapter's confirm action (WebConfirmer; a test's
// stand-in records it), limits the Provider limit's reads the 24-hour usage comes from, chats
// stores Start tokens, and now is the Instance clock a quota lookup is read against.
func New(bus *events.Bus, cipher *secrets.Cipher, catalog *messaging.Catalog, adapters *inbound.Registry, appURL origin.Origin, confirm Confirmer, limits *providerlimit.Module, chats *bindings.Chats, accounts *connections.Module, now func() time.Time, smsCallbacks providerexec.SMSCallbackConfigurer, providerCatalog *providercatalog.Module) *Module {
	return &Module{
		bus: bus, cipher: cipher, catalog: catalog, adapters: adapters, appURL: appURL, confirm: confirm,
		limits: limits, chats: chats, accounts: accounts, now: now, smsCallbacks: smsCallbacks, providerCatalog: providerCatalog,
	}
}

// Get returns one Integration of the Workspace, with its provider state (ADR 0168). An unknown id
// is ErrNotFound.
func (m *Module) Get(ctx context.Context, s *ent.Scoped, id int64) (*ent.Integration, error) {
	row, err := withStateByID(ctx, s, id)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	return row, nil
}

// editable returns the Integration of the id for its owner to change. A deleted one is read, never
// changed (ADR 0100): it is ErrNotFound, as an unknown id is.
func (m *Module) editable(ctx context.Context, s *ent.Scoped, id int64) (*ent.Integration, error) {
	row, err := m.Get(ctx, s, id)
	if err != nil {
		return nil, err
	}
	if err := refuseDiscarded(row); err != nil {
		return nil, err
	}
	return row, nil
}

// SMTPConfig and SESConfig are the write-side provider settings, secrets included.
type (
	// InboxConfig is the Test inbox's settings: it has none.
	InboxConfig struct{}

	SMTPConfig struct {
		ConnectionID     int64
		ExecutorProvider string
		Host             string
		Port             int
		Username         string
		Password         string
		From             string
		FromName         string
	}
	SESConfig struct {
		ConnectionID    int64
		Region          string
		AccessKeyID     string
		SecretAccessKey string
		From            string
		FromName        string
		Endpoint        string
		// ConfigurationSet is the SES configuration set every send names; empty names none.
		ConfigurationSet string
	}
)

// ConfigInput carries exactly one provider's settings.
type ConfigInput struct {
	SMTP     *SMTPConfig
	SES      *SESConfig
	Inbox    *InboxConfig
	Telegram *TelegramConfig
	Twilio   *TwilioConfig
	Vonage   *VonageConfig
}

// CreateInput is a new Integration. A blank Name names it after where it sends from (defaultName).
// Enabled defaults to true when nil; a nil Provider limit is no limit. The first Integration of a
// Channel is its default whatever IsDefault says, but a Test inbox.
type CreateInput struct {
	Name         string
	Enabled      *bool
	IsDefault    bool
	MaxPerSecond *int
	MaxPerDay    *int
	Config       ConfigInput
	// Inbound is the Inbound adapter to read callbacks with, and its settings (ADR 0254).
	Inbound inbound.Settings
}

// UpdateInput is a patch of an Integration: a field that keeps leaves the stored value. A Provider
// limit clears to no limit. An absent Config leaves the credentials as they are; inside a set Config,
// blank secrets keep the stored secret. Name, Enabled, IsDefault and Config cannot be cleared.
type UpdateInput struct {
	// Revision is the Integration's revision the edit was made on (ADR 0119); nil names none, and
	// the last write wins (ADR 0205).
	Revision     *int64
	Name         patch.Field[string]
	Enabled      patch.Field[bool]
	IsDefault    patch.Field[bool]
	MaxPerSecond patch.Field[int]
	MaxPerDay    patch.Field[int]
	Config       patch.Field[ConfigInput]
	// Inbound sets the Inbound adapter and its settings in full, or clears it; RetireSecrets drops
	// the retiring value of every rotating secret (see sealInbound).
	Inbound       patch.Field[inbound.Settings]
	RetireSecrets bool
}

// Create validates and stores an Integration, sealing its credentials, and answers its View.
func (m *Module) Create(ctx context.Context, s *ent.Scoped, in CreateInput) (View, error) {
	return m.create(ctx, s, in, nil)
}

func (m *Module) create(ctx context.Context, s *ent.Scoped, in CreateInput, managed *connections.PreparedManagedVonage) (View, error) {
	if err := checkProviderLimit(in.MaxPerSecond, in.MaxPerDay); err != nil {
		return View{}, err
	}
	config, err := m.withEmailAccount(ctx, s, in.Config)
	if err != nil {
		return View{}, err
	}
	in.Config = config
	if err := missingCredential(in.Config); err != nil {
		return View{}, err
	}
	provider, channel, plaintext, err := m.encode(in.Config)
	if err != nil {
		return View{}, err
	}
	name, err := validation.Name(cmp.Or(strings.TrimSpace(in.Name), defaultName(in.Config)))
	if err != nil {
		return View{}, err
	}
	kind, err := kindOf(provider)
	if err != nil {
		return View{}, err
	}
	if err := m.validateNewSender(ctx, s, in.Config, managed); err != nil {
		return View{}, err
	}
	in.Inbound = kind.adapters.defaulted(in.Inbound, in.Config)
	if err := kind.requireLimit(plaintext, in.MaxPerSecond, in.MaxPerDay); err != nil {
		return View{}, err
	}
	plaintext, err = m.senderConfig(ctx, kind, in.Config, plaintext)
	if err != nil {
		return View{}, err
	}
	enabled := lo.FromPtrOr(in.Enabled, true)
	adapter, settings := kind.adapters.created(in.Inbound)
	inb, err := m.sealInbound(nil, inboundChange{
		adapter: setIf(adapter), adapterRule: kind.adapters,
	})
	if err != nil {
		return View{}, err
	}
	key := credentials.GenerateIngestKey()
	var undo func()

	var row *ent.Integration
	insert := func(ts *ent.Scoped, q events.Enqueuer, isDefault bool) error {
		if err := m.authorizeEmailSender(ctx, ts, in.Config, inb); err != nil {
			return err
		}
		c := connection{plaintext: plaintext, connectionID: senderConnection(&in.Config), key: key, settings: settings, enabled: enabled}
		var err error
		plaintext, undo, err = m.connectNewSender(ctx, ts, kind.hook, in.Config, c)
		if err != nil {
			return err
		}
		sealed, err := m.cipher.Encrypt(plaintext)
		if err != nil {
			return err
		}
		create := ts.Integration().Create().
			SetName(name).
			SetChannel(channel).
			SetProvider(provider).
			SetConfigEncrypted(sealed).
			SetIngestKey(key).
			SetNillableInboundAdapter(inb.adapter).
			SetNillableInboundForm(inb.form).
			SetEnabled(enabled).
			SetIsDefault(isDefault).
			SetNillableMaxPerSecond(in.MaxPerSecond).
			SetNillableMaxPerDay(in.MaxPerDay)
		create.SetNillableConnectionID(senderConnection(&in.Config))
		if inb.sealed != nil {
			create.SetInboundSettingsEncrypted(*inb.sealed)
		}
		row, err = saveNewSender(ctx, ts, create, kind)
		if err != nil {
			return err
		}
		return m.discoverQuota(ctx, q, row)
	}
	if in.IsDefault || provider != providers.Inbox {
		// Choose the first Integration under the same Workspace lock that serializes new defaults
		// with promotions and deletions (ADR 0108).
		err = m.bus.WithinWorkspaceLockEnqueueTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher, q events.Enqueuer) error {
			isDefault, err := prepareDefault(ctx, wl, provider, channel, in.IsDefault)
			if err != nil {
				return err
			}
			if managed != nil {
				account, err := m.accounts.InsertManagedVonage(ctx, wl, managed)
				if err != nil {
					return err
				}
				in.Config.Vonage.ConnectionID = account.ID
			}
			return insert(wl.Scope(), q, isDefault)
		})
	} else {
		err = m.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher, q events.Enqueuer) error {
			return insert(ts, q, false)
		})
	}
	if err != nil {
		if undo != nil {
			// The provider was pointed at a hook that was never saved.
			undo()
		}
		return View{}, err
	}
	return m.viewOf(ctx, s, row)
}

// Update applies a partial edit and answers the View of the result. An unknown id, or a deleted
// Integration's, is ErrNotFound. An edit made on a revision the Integration has moved past is
// ErrRevisionChanged (ADR 0119): refused before a provider is asked anything about new
// credentials, and again by the write, which is conditional on it.
func (m *Module) Update(ctx context.Context, s *ent.Scoped, id int64, in UpdateInput) (View, error) {
	row, err := m.editableRevision(ctx, s, id, in.Revision)
	if err != nil {
		return View{}, err
	}
	kind, err := kindOf(row.Provider)
	if err != nil {
		return View{}, err
	}
	if cfg, ok := in.Config.Get(); ok && in.Inbound.IsKeep() {
		if signed := signedWithAuthToken(cfg, nil); signed != nil {
			in.Inbound = patch.Set(signed)
		}
	}

	// Validate and collect the changes up front so a refusal short-circuits before the
	// transaction opens.
	var name *string
	if raw, ok := in.Name.Get(); ok {
		n, err := validation.Name(raw)
		if err != nil {
			return View{}, err
		}
		name = &n
	}
	if err := checkProviderLimit(in.MaxPerSecond.Ptr(), in.MaxPerDay.Ptr()); err != nil {
		return View{}, err
	}
	if err := kind.adapters.fitsWrite(in.Inbound); err != nil {
		return View{}, err
	}
	var edit configEdit

	// The save holds the Workspace's lock (ADR 0108): a promotion to default and a new config, which
	// may change the From its sends go out with, move Live use, which the Removal check of a deletion
	// reads under the lock. A deletion that holds it first leaves no row to edit.
	var updated *ent.Integration
	promote, _ := in.IsDefault.Get()
	err = m.bus.WithinWorkspaceLockEnqueueTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher, q events.Enqueuer) error {
		// Reload under the Workspace lock so key and webhook state describe the same revision.
		var err error
		row, err = m.editableRevision(ctx, wl.Scope(), id, in.Revision)
		if err != nil {
			return err
		}
		edit, err = m.prepareConfigEdit(ctx, wl.Scope(), kind, row, in)
		if err != nil {
			return err
		}
		sealed := edit.sealed
		if err := m.keepsProviderLimit(kind, row, sealed, in); err != nil {
			return err
		}
		inb, err := m.sealInbound(row, inboundChange{
			adapter: in.Inbound, retireSecrets: in.RetireSecrets, adapterRule: kind.adapters,
		})
		if err != nil {
			return err
		}
		connectionID, err := m.editSender(ctx, wl.Scope(), row, in.Config.Ptr(), inb, &edit)
		if err != nil {
			return err
		}
		sealed = edit.sealed
		updated, err = saveEdit(ctx, wl, row, in.Revision, promote, func(upd *ent.IntegrationScopedUpdateOne) {
			applyEdit(upd, in, name, sealed, inb)
			upd.SetNillableConnectionID(connectionID)
		})
		if err != nil {
			return err
		}
		var rate *int
		if edit.connected {
			rate = kind.perSecond
		}
		if err := renewState(ctx, wl.Scope(), updated, sealed != nil, rate); err != nil {
			return err
		}
		if updated, err = withStateByID(ctx, wl.Scope(), row.ID); err != nil {
			return err
		}
		if sealed == nil {
			return nil
		}
		// New credentials or endpoint: what the provider allows may have changed.
		return m.discoverQuota(ctx, q, updated)
	})
	if err != nil {
		return View{}, err
	}
	if edit.afterCommit != nil {
		edit.afterCommit(ctx, s, updated)
	}
	return m.viewOf(ctx, s, updated)
}

func (m *Module) editableRevision(ctx context.Context, s *ent.Scoped, id int64, revision *int64) (*ent.Integration, error) {
	row, err := m.editable(ctx, s, id)
	if err != nil {
		return nil, err
	}
	if revision != nil && row.Revision != *revision {
		return nil, ErrRevisionChanged
	}
	return row, nil
}

func (m *Module) prepareConfigEdit(ctx context.Context, s *ent.Scoped, kind providerKind, row *ent.Integration, in UpdateInput) (configEdit, error) {
	if kind.hook != nil {
		return kind.hook.edit(m, ctx, s, row, in)
	}
	sealed, err := m.sealEditedConfig(ctx, s, kind, row, in.Config.Ptr())
	return configEdit{sealed: sealed}, err
}

// saveEdit writes an Update to the Integration row: apply sets what it changes and promote makes it
// its Channel's default. A promotion and a new config move Live use, so it takes the Workspace's
// lock (ADR 0108). A promotion clears the channel's current default first, in the same transaction.
// The write is made on revision (ADR 0119), and its miss is told at the write: a Delete that landed
// meanwhile leaves no row to edit (ErrNotFound), and a write since the edit was read is
// ErrRevisionChanged; a nil revision names none, and the last write wins (ADR 0205).
func saveEdit(ctx context.Context, wl *ent.WorkspaceLocked, row *ent.Integration, revision *int64, promote bool, apply func(*ent.IntegrationScopedUpdateOne)) (*ent.Integration, error) {
	if promote {
		if err := clearDefault(ctx, wl, row.Channel, row.ID); err != nil {
			return nil, err
		}
	}
	upd := wl.Integration().EditAt(row.ID, revision).Where(integration.DiscardedAtIsNil()).
		Refusing(ErrNotFound, ErrRevisionChanged, refuseDiscarded)
	apply(upd)
	var updated *ent.Integration
	err := constraints.Write(ctx, wl, func() (err error) {
		updated, err = upd.Save(ctx)
		return err
	})
	return updated, err
}

// withStateByID reads the Integration id of the scope, deleted or not, with its provider state (ADR
// 0168).
func withStateByID(ctx context.Context, s *ent.Scoped, id int64) (*ent.Integration, error) {
	return s.Integration().QueryWithDiscarded().Where(integration.ID(id)).WithProviderState().Only(ctx)
}

// withState is the query of the scope's kept Integrations, each with its provider state (ADR 0168).
func withState(s *ent.Scoped) *ent.IntegrationQuery {
	return s.Integration().Query().WithProviderState()
}

// renewState writes, on the transaction s of a save of saved, what the save changes of the
// provider's word on it. New credentials (newCredentials) may name another account: the account's
// standing read with the old ones goes until the read the save schedules, so a failed one holds
// nothing, and the provider's refusal of the old ones is lifted. A provider just connected again
// is held to its own rate (rate, nil when there is none to store).
func renewState(ctx context.Context, s *ent.Scoped, saved *ent.Integration, newCredentials bool, rate *int) error {
	if !newCredentials && rate == nil {
		return nil
	}
	upd := stateOf(s, saved.ID)
	if newCredentials {
		upd.ClearProviderEnforcement().SetProviderSandbox(false)
	}
	if rate != nil {
		upd.SetProviderMaxPerSecond(*rate)
	}
	if err := wroteState(upd.Save(ctx)); err != nil {
		return err
	}
	if !newCredentials {
		return nil
	}
	state, err := s.IntegrationProviderState().Query().Where(integrationproviderstate.IntegrationID(saved.ID)).Only(ctx)
	if err != nil {
		return err
	}
	saved.Edges.ProviderState = state
	return renewCredentials(ctx, s, saved)
}

// refuseDiscarded is ErrNotFound for a deleted Integration, which is discarded and kept (ADR 0049).
func refuseDiscarded(row *ent.Integration) error {
	if row.DiscardedAt != nil {
		return ErrNotFound
	}
	return nil
}

// sealEditedConfig validates an edited provider config and seals it, nil when the edit sends
// none. Secrets are redacted on read, so a partial edit re-sends blank secret fields: the stored
// secrets are carried forward instead of being overwritten with nothing (kind.merge). What the
// provider says of the config is asked anew (kind.checkConfig: an SES config's configuration set).
func (m *Module) sealEditedConfig(ctx context.Context, scope *ent.Scoped, kind providerKind, row *ent.Integration, cfg *ConfigInput) (*string, error) {
	if cfg == nil {
		return nil, nil
	}
	smtpConnected := cfg.SMTP != nil && cfg.SMTP.ConnectionID != 0
	sesConnected := cfg.SES != nil && cfg.SES.ConnectionID != 0
	if row.ConnectionID != nil && ((row.Provider == providers.SMTP && cfg.SMTP != nil && !smtpConnected) ||
		(row.Provider == providers.SES && cfg.SES != nil && !sesConnected)) {
		return nil, refuse(fieldname.Config, i18n.ErrorsIntegrationKindMismatch, nil)
	}
	config, err := m.withEmailAccount(ctx, scope, *cfg)
	if err != nil {
		return nil, err
	}
	provider, _, plaintext, err := m.marshal(config)
	if err != nil {
		return nil, err
	}
	if provider != row.Provider {
		return nil, refuse(fieldname.Config, i18n.ErrorsIntegrationKindMismatch, nil)
	}
	prev, err := m.cipher.Decrypt(row.ConfigEncrypted)
	if err != nil {
		return nil, err
	}
	// The stored secrets are carried over before the config is checked: a blank one is kept.
	if kind.merge != nil && !sesConnected && !smtpConnected {
		if plaintext, err = kind.merge(plaintext, prev); err != nil {
			return nil, err
		}
	}
	if err := m.validate(provider, plaintext); err != nil {
		return nil, err
	}
	if vonage := cfg.Vonage; vonage != nil {
		options := connections.VonageSenderOptions{From: vonage.From, Dependencies: vonage.Dependencies}
		if err := m.accounts.ValidateVonageSender(ctx, scope, vonage.ConnectionID, options); err != nil {
			return nil, err
		}
	}
	if kind.checkConfig != nil {
		if plaintext, err = kind.checkConfig(m, ctx, plaintext); err != nil {
			return nil, err
		}
	}
	switch {
	case sesConnected:
		plaintext, err = withoutSESCredentials(plaintext)
	case smtpConnected:
		plaintext, err = withoutSMTPCredentials(plaintext)
	}
	if err != nil {
		return nil, err
	}
	enc, err := m.cipher.Encrypt(plaintext)
	if err != nil {
		return nil, err
	}
	return &enc, nil
}

// applyEdit sets on upd what an Update changes: the validated name, the sealed config, the inbound
// side and the plain settings the edit names.
func applyEdit(upd *ent.IntegrationScopedUpdateOne, in UpdateInput, name, sealed *string, inb inboundSide) {
	if name != nil {
		upd.SetName(*name)
	}
	in.Enabled.ApplySet(upd.SetEnabled)
	if sealed != nil {
		// What the provider said of the old credentials goes after the save (renewState).
		upd.SetConfigEncrypted(*sealed)
	}
	if inb.apply {
		if inb.adapter == nil {
			upd.ClearInboundAdapter().ClearInboundForm().ClearInboundSettingsEncrypted()
		} else {
			upd.SetInboundAdapter(*inb.adapter).SetNillableInboundForm(inb.form).SetInboundSettingsEncrypted(*inb.sealed)
			if inb.form == nil {
				upd.ClearInboundForm()
			}
		}
	}
	in.MaxPerSecond.Apply(upd.SetMaxPerSecond, upd.ClearMaxPerSecond)
	in.MaxPerDay.Apply(upd.SetMaxPerDay, upd.ClearMaxPerDay)
	in.IsDefault.ApplySet(upd.SetIsDefault)
}

// HoldsWebhook reports whether the Integration holds its provider's side of its hook, which its
// deletion lets go of: a Telegram bot's webhook, held by a kept one that is enabled. Deleting one
// queues the release of the webhook (ReleaseWebhookArgs).
func HoldsWebhook(row *ent.Integration) bool {
	held := heldOf(row.Provider)
	return held != nil && held.holds(row)
}

// ReleaseWebhook lets the bot of a deleted Telegram Integration go of its webhook, best effort: a
// refusal of Telegram is logged and not retried, as the release on disabling a bot is. It is the
// work of the job ReleaseWebhookArgs, queued by the deletion; row is the Integration as the job
// reads it, and a kept one or one of another provider holds what it holds, so nothing is released.
// Nor is a bot connected again since, which a kept Integration of any Workspace now holds: deleting
// its webhook would take the new Integration's (ADR 0145). An error checking the claim is
// returned for the job to retry.
func (m *Module) ReleaseWebhook(ctx context.Context, s *ent.Scoped, row *ent.Integration) error {
	held := heldOf(row.Provider)
	if held == nil || row.DiscardedAt == nil {
		return nil
	}
	return held.release(m, ctx, s, row)
}

// requireProviderLimit refuses an Integration that leaves its Provider limit to the caller (an SES
// one with its own endpoint, ADR 0067) left without either value.
func requireProviderLimit(perSecond, perDay *int) error {
	var missing []error
	if perSecond == nil {
		missing = append(missing, ErrProviderLimitRequired.On(fieldname.MaxPerSecond))
	}
	if perDay == nil {
		missing = append(missing, ErrProviderLimitRequired.On(fieldname.MaxPerDay))
	}
	return limitLabels.Fields(missing...)
}

// ErrProviderLimitRequired is a Provider limit an SES Integration with a custom endpoint leaves out.
var ErrProviderLimitRequired = validation.Refuse("integrations: the provider limit is required",
	i18n.ErrorsIntegrationProviderLimitRequired)

// limitLabels words the Provider limit fields for a person: a refusal of both names them so.
var limitLabels = validation.Labels{
	fieldname.MaxPerSecond: i18n.FieldsMaxPerSecond,
	fieldname.MaxPerDay:    i18n.FieldsMaxPerDay,
}

// checkProviderLimit refuses a Provider limit outside the contract's bounds; nil leaves it unset.
func checkProviderLimit(perSecond, perDay *int) error {
	var refusals []error
	if perSecond != nil {
		refusals = append(refusals, validation.Range(fieldname.MaxPerSecond, *perSecond,
			integrationbounds.MaxPerSecondMin, integrationbounds.MaxPerSecondMax))
	}
	if perDay != nil {
		refusals = append(refusals, validation.Range(fieldname.MaxPerDay, *perDay,
			workspacebounds.MaxPerDayMin, workspacebounds.MaxPerDayMax))
	}
	return limitLabels.Fields(refusals...)
}

// refuse is the refusal of the request field named field, worded by key with args.
func refuse(field string, key i18n.ID, args map[string]any) error {
	return validation.RefuseField(field, "integrations: "+key.Key(), key).Args(args)
}

// keepsProviderLimit applies the kind's Provider limit rule (requireLimit) to what an Update
// leaves: the edited config (sealed) or the stored one, and each limit as edited or as stored.
func (m *Module) keepsProviderLimit(kind providerKind, row *ent.Integration, sealed *string, in UpdateInput) error {
	if kind.limitRequired == nil {
		return nil
	}
	config := lo.FromPtrOr(sealed, row.ConfigEncrypted)
	plaintext, err := m.cipher.Decrypt(config)
	if err != nil {
		return err
	}
	return kind.requireLimit(plaintext, in.MaxPerSecond.Over(row.MaxPerSecond), in.MaxPerDay.Over(row.MaxPerDay))
}

// discoverQuota queues a saved Integration's send quota lookup (ADR 0023) on q, the transaction of
// the save, when its provider can report one (SES; the Test inbox its own ceiling), so the lookup
// is queued iff the save commits. Providers without a quota are skipped.
func (m *Module) discoverQuota(ctx context.Context, q events.Enqueuer, row *ent.Integration) error {
	if !m.reportsQuota(ctx, row) {
		return nil
	}
	return q.Enqueue(ctx, RefreshQuotaArgs{WorkspaceID: row.WorkspaceID, IntegrationID: row.ID}, nil)
}

// reportsQuota reports whether the Integration's provider can say what it allows: whether its
// sender is a messaging.QuotaReader.
func (m *Module) reportsQuota(ctx context.Context, row *ent.Integration) bool {
	if m.catalog == nil {
		return false
	}
	_, ok, err := m.quotaReader(ctx, nil, row)
	return err == nil && ok
}

// clearDefault unsets the channel's default Integration unless it is promoted, the one about to be
// made default (0 for a new one), under the Workspace's lock the promotion needs (ADR 0108).
func clearDefault(ctx context.Context, l *ent.WorkspaceLocked, channel channels.Channel, promoted int64) error {
	_, err := l.Integration().Update().
		Where(integration.ChannelEQ(channel), integration.IsDefault(true), integration.IDNEQ(promoted)).
		SetIsDefault(false).
		Save(ctx)
	return err
}

// encode validates the provider config, derives the provider and channel, and returns
// the cleartext JSON to seal.
func (m *Module) encode(in ConfigInput) (providers.Provider, channels.Channel, []byte, error) {
	provider, channel, plaintext, err := m.marshal(in)
	if err != nil {
		return "", "", nil, err
	}
	if in.Telegram == nil && in.Twilio == nil {
		if err := m.validate(provider, plaintext); err != nil {
			return "", "", nil, err
		}
	}
	return provider, channel, plaintext, nil
}

// marshal derives the provider and channel of a config and returns its cleartext JSON, its text
// trimmed and a secret as it is. A Telegram or Twilio config is checked here; any other by
// validate, once an edit has carried its stored secrets over.
func (m *Module) marshal(in ConfigInput) (providers.Provider, channels.Channel, []byte, error) {
	var (
		provider  providers.Provider
		plaintext []byte
		err       error
	)
	switch {
	case in.SMTP != nil:
		c := in.SMTP
		provider = providers.SMTP
		from, err := parseFrom(c.From)
		if err != nil {
			return "", "", nil, err
		}
		plaintext, err = json.Marshal(smtp.Config{
			ExecutorProvider: c.ExecutorProvider, Host: strings.TrimSpace(c.Host), Port: c.Port, Username: strings.TrimSpace(c.Username), Password: c.Password,
			From: from, FromName: strings.TrimSpace(c.FromName),
		})
		return provider, provider.Channel(), plaintext, err
	case in.SES != nil:
		c := in.SES
		provider = providers.SES
		set := strings.TrimSpace(c.ConfigurationSet)
		if err := validConfigurationSet(set); err != nil {
			return "", "", nil, err
		}
		from, err := parseFrom(c.From)
		if err != nil {
			return "", "", nil, err
		}
		plaintext, err = json.Marshal(ses.Config{
			Region: strings.TrimSpace(c.Region), AccessKeyID: strings.TrimSpace(c.AccessKeyID),
			SecretAccessKey: c.SecretAccessKey, From: from, FromName: strings.TrimSpace(c.FromName),
			Endpoint: strings.TrimSpace(c.Endpoint), ConfigurationSet: set,
		})
		return provider, provider.Channel(), plaintext, err
	case in.Inbox != nil:
		provider = providers.Inbox
		plaintext = []byte("{}")
	case in.Vonage != nil:
		from := strings.TrimSpace(in.Vonage.From)
		if from == "" {
			return "", "", nil, refuse(validation.Nested(fieldname.Config, fieldname.From), i18n.ErrorsIntegrationVonageFrom, nil)
		}
		plaintext, err := json.Marshal(vonagesms.Config{From: from, Dependencies: in.Vonage.Dependencies})
		return providers.Vonage, providers.Vonage.Channel(), plaintext, err
	case in.Twilio != nil:
		// A blank secret is an update that keeps the stored one; the rest of the config is checked
		// when it connects.
		c := twilioStored(in.Twilio)
		if c.Secret == "" {
			c.Secret = "kept"
		}
		if err := validTwilio(c); err != nil {
			return "", "", nil, err
		}
		plaintext, err = json.Marshal(twilioStored(in.Twilio))
		return providers.Twilio, providers.Twilio.Channel(), plaintext, err
	case in.Telegram != nil:
		// A blank token is an update that keeps the stored one; the bot's id and @username come from
		// getMe when it connects.
		token := tokenOf(in.Telegram)
		if token != "" && !telegram.ValidToken(token) {
			return "", "", nil, tokenFormatError()
		}
		plaintext, err = json.Marshal(telegram.Config{Token: token})
		return providers.Telegram, providers.Telegram.Channel(), plaintext, err
	default:
		return "", "", nil, configError(errUnknownProvider)
	}
	return provider, provider.Channel(), plaintext, nil
}

// validate checks a config as its provider does. A field the provider cannot do without, left
// blank, is refused on that field.
func (m *Module) validate(provider providers.Provider, plaintext []byte) error {
	if _, ok := m.catalog.Descriptor(provider); !ok {
		return configError(errUnknownProvider)
	}
	if err := blankField(provider, plaintext); err != nil {
		return err
	}
	if err := m.catalog.Validate(provider, plaintext); err != nil {
		return configError(err)
	}
	return nil
}

// blankField refuses an SMTP config without its host, or an SES one without its region or its
// access key ID, on that field.
func blankField(provider providers.Provider, plaintext []byte) error {
	switch provider {
	case providers.SMTP:
		var c smtp.Config
		if err := json.Unmarshal(plaintext, &c); err != nil {
			return err
		}
		return requiredField(fieldname.Host, c.Host, 1)
	case providers.SES:
		var c ses.Config
		if err := json.Unmarshal(plaintext, &c); err != nil {
			return err
		}
		return cmp.Or(
			requiredField(fieldname.Region, c.Region, 1),
			requiredField("accessKeyId", c.AccessKeyID, integrationbounds.NewSecretMinLength),
			validEndpoint(c.Endpoint))
	case providers.Inbox, providers.Telegram, providers.Twilio, providers.Vonage:
		// A Test inbox has no fields, and a bot's or an account's are checked with its provider.
	}
	return nil
}

// requiredField refuses a config field that is shorter than the contract's minimum, as a blank
// one, on that field.
func requiredField(field, value string, minLength int) error { //nolint:unparam // each generated bound is 1 today, and a contract that raises one changes no caller
	if validation.MinLength(field, value, minLength) == nil {
		return nil
	}
	return refuse(validation.Nested(fieldname.Config, field), i18n.ErrorsIntegrationFieldRequired, nil)
}

// validEndpoint refuses an SES endpoint the contract does not allow: an https URL of at most the
// contract's length. A config with none is Amazon SES.
func validEndpoint(endpoint string) error {
	if endpoint == "" {
		return nil
	}
	field := validation.Nested(fieldname.Config, "endpoint")
	if err := validation.MaxLength(field, endpoint, integrationbounds.SesEndpointMaxLength); err != nil {
		return err
	}
	return validation.Pattern(field, endpoint, integrationbounds.SesEndpointPattern)
}

// missingCredential refuses a new Integration's credential left blank, on its field: a blank secret
// keeps a stored one, and a new Integration has none. An SMTP server may take no password.
func missingCredential(c ConfigInput) error {
	switch {
	case c.SES != nil:
		return cmp.Or(
			requiredField("accessKeyId", strings.TrimSpace(c.SES.AccessKeyID), integrationbounds.NewSecretMinLength),
			requiredField("secretAccessKey", c.SES.SecretAccessKey, integrationbounds.NewSecretMinLength))
	case c.Twilio != nil:
		return requiredField(fieldname.Secret, strings.TrimSpace(c.Twilio.Secret), integrationbounds.NewSecretMinLength)
	}
	return nil
}

// defaultName is what an Integration created without a name is called: after where it sends from.
func defaultName(c ConfigInput) string {
	switch {
	case c.SMTP != nil:
		return strings.TrimSpace(c.SMTP.Host)
	case c.SES != nil:
		if u, err := url.Parse(strings.TrimSpace(c.SES.Endpoint)); err == nil && u.Host != "" {
			return u.Host
		}
		return "Amazon SES (" + strings.TrimSpace(c.SES.Region) + ")"
	case c.Inbox != nil:
		return "Test inbox"
	case c.Telegram != nil:
		return "Telegram bot"
	case c.Vonage != nil:
		return "SMS (" + strings.TrimSpace(c.Vonage.From) + ")"
	case c.Twilio != nil:
		return "Twilio (" + strings.TrimSpace(c.Twilio.From) + ")"
	}
	return ""
}

// prepareDefault chooses the Channel's first Integration or a requested default, and clears any
// previous default in the same locked transaction. A Test inbox is the default only when asked
// (ADR 0058).
func prepareDefault(ctx context.Context, wl *ent.WorkspaceLocked, provider providers.Provider, channel channels.Channel, asked bool) (bool, error) {
	if !asked && provider != providers.Inbox {
		kept, err := wl.Integration().Query().Where(integration.ChannelEQ(channel)).Exist(ctx)
		if err != nil || kept {
			return false, err
		}
		asked = true
	}
	if asked {
		return true, clearDefault(ctx, wl, channel, 0)
	}
	return false, nil
}

// signedWithAuthToken is the twilio adapter a write names, given the adapter it names (nil: none)
// and its config. A Twilio account that sends with its Auth Token has its callbacks signed with that
// token too, so a token typed as the send secret is also the adapter's Auth Token, unless the write
// gives one. Any other write's adapter is as given: nil when it names none.
func signedWithAuthToken(c ConfigInput, given inbound.Settings) inbound.Settings {
	if c.Twilio == nil || twilioKind(strings.TrimSpace(c.Twilio.APIKeySID)) != KindTwilioAuthToken {
		return given
	}
	if given != nil && given.Adapter() != inboundadapter.Twilio {
		return given
	}
	secret := strings.TrimSpace(c.Twilio.Secret)
	if given == nil && secret == "" {
		return nil
	}
	twilioSettings, _ := given.(inbound.TwilioSettings)
	if secret != "" && strings.TrimSpace(twilioSettings.AuthToken.Current) == "" {
		twilioSettings.AuthToken = inbound.NewSecret(secret)
	}
	return twilioSettings
}

// configError is a provider config the catalog refuses, worded by the catalog's own reason.
func configError(err error) error {
	return refuse(fieldname.Config, i18n.ErrorsIntegrationConfigInvalid, map[string]any{detailKey: err.Error()})
}

// mergeSMTP carries forward a stored secret that the client did not resupply. Secrets are
// redacted on read, so a config update re-sends a blank secret field: blank means "keep the stored
// value", not "clear it". A stored secret is only ever sent to the place and as the identity it
// was saved for, so it is kept only while that destination is unchanged (SMTP: host, port,
// username; SES, mergeSES: region, endpoint, access key id). Pointing the Integration elsewhere
// with a blank secret is a refusal, never a silent carry-over: the caller must supply the secret
// again. The provider kind is guaranteed to match (checked before this is called).
func mergeSMTP(next, prev []byte) ([]byte, error) {
	var n, p smtp.Config
	if err := json.Unmarshal(next, &n); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(prev, &p); err != nil {
		return nil, err
	}
	if n.Password == "" && p.Password != "" {
		if n.Host != p.Host || n.Port != p.Port || n.Username != p.Username {
			return nil, secretRequired(fieldname.Password)
		}
		n.Password = p.Password
	}
	return json.Marshal(n)
}

// mergeSES is mergeSMTP for an SES config: a blank access key id keeps the stored one, which is
// never read back whole, and the secret key is kept while the region, the endpoint and the access
// key id stay.
func mergeSES(next, prev []byte) ([]byte, error) {
	var n, p ses.Config
	if err := json.Unmarshal(next, &n); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(prev, &p); err != nil {
		return nil, err
	}
	// Which of the two kinds an Integration is, is fixed when it is created (ADR 0234).
	if sesKind(n.Endpoint) != sesKind(p.Endpoint) {
		return nil, refuse(fieldname.Config, i18n.ErrorsIntegrationKindMismatch, nil)
	}
	if n.AccessKeyID == "" {
		n.AccessKeyID = p.AccessKeyID
	}
	if n.SecretAccessKey == "" && p.SecretAccessKey != "" {
		if n.Region != p.Region || n.Endpoint != p.Endpoint || n.AccessKeyID != p.AccessKeyID {
			return nil, secretRequired("secretAccessKey")
		}
		n.SecretAccessKey = p.SecretAccessKey
	}
	return json.Marshal(n)
}

// secretRequired refuses a blank secret on its field (a config's own) that would be sent somewhere
// else than the stored one was saved for.
func secretRequired(field string) error {
	return refuse(validation.Nested(fieldname.Config, field), i18n.ErrorsIntegrationSecretRequired, nil)
}

// RedactedConfig is the read-side provider config: no password, no secret key.
type RedactedConfig struct {
	SMTP     *RedactedSMTP
	SES      *RedactedSES
	Inbox    *RedactedInbox
	Telegram *RedactedTelegram
	Twilio   *RedactedTwilio
	Vonage   *VonageConfig
}

type (
	// RedactedInbox is the Test inbox's config: it has no field.
	RedactedInbox struct{}

	RedactedSMTP struct {
		ConnectionID     int64
		ExecutorProvider string
		Host             string
		Port             int
		Username         string
		From             string
		FromName         string
	}
	RedactedSES struct {
		ConnectionID     int64
		Region           string
		From             string
		FromName         string
		Endpoint         string
		AccessKeyIDLast4 string
		ConfigurationSet string
		// ConfigurationSetMissing is the warning that SES said, at the last save, that it has no
		// such configuration set.
		ConfigurationSetMissing bool
	}
)

// Redact opens the stored config and returns it without secrets.
func (m *Module) Redact(row *ent.Integration) (RedactedConfig, error) {
	plaintext, err := m.cipher.Decrypt(row.ConfigEncrypted)
	if err != nil {
		return RedactedConfig{}, err
	}
	kind, err := kindOf(row.Provider)
	if err != nil {
		return RedactedConfig{}, err
	}
	cfg, err := kind.redact(plaintext)
	if row.ConnectionID != nil {
		if cfg.SES != nil {
			cfg.SES.ConnectionID = *row.ConnectionID
		}
		if cfg.SMTP != nil {
			cfg.SMTP.ConnectionID = *row.ConnectionID
		}
		if cfg.Telegram != nil {
			cfg.Telegram.ConnectionID = *row.ConnectionID
		}
	}
	if err == nil && cfg.Vonage != nil {
		if row.ConnectionID == nil {
			return RedactedConfig{}, messaging.ErrUnusableConfig
		}
		cfg.Vonage.ConnectionID = *row.ConnectionID
	}
	return cfg, err
}

// redactSMTP is the read side of a stored SMTP config.
func redactSMTP(plaintext []byte) (RedactedConfig, error) {
	var c smtp.Config
	if err := json.Unmarshal(plaintext, &c); err != nil {
		return RedactedConfig{}, err
	}
	return RedactedConfig{SMTP: &RedactedSMTP{
		ExecutorProvider: c.ExecutorProvider, Host: c.Host, Port: c.Port, Username: c.Username, From: c.From.String(), FromName: c.FromName,
	}}, nil
}

// redactSES is the read side of a stored SES config: the access key id's last four characters.
func redactSES(plaintext []byte) (RedactedConfig, error) {
	var c ses.Config
	if err := json.Unmarshal(plaintext, &c); err != nil {
		return RedactedConfig{}, err
	}
	last4 := c.AccessKeyID
	if n := len(last4); n > 4 {
		last4 = last4[n-4:]
	}
	return RedactedConfig{SES: &RedactedSES{
		Region: c.Region, From: c.From.String(), FromName: c.FromName, Endpoint: c.Endpoint, AccessKeyIDLast4: last4,
		ConfigurationSet: c.ConfigurationSet, ConfigurationSetMissing: c.ConfigurationSetMissing,
	}}, nil
}

// redactInbox is the read side of the Test inbox's config, which has no field.
func redactInbox([]byte) (RedactedConfig, error) {
	return RedactedConfig{Inbox: &RedactedInbox{}}, nil
}

// parseFrom is a provider's default From written in a config, in its Email case with its domain in
// ASCII (ADR 0244), refused on the config's `from` field.
func parseFrom(raw string) (emailaddress.Address, error) {
	return validation.ParseEmail(validation.Nested(fieldname.Config, fieldname.From), raw)
}

// setIf is a patch that sets the settings a create names, and keeps (names nothing) when it names none.
func setIf(s inbound.Settings) patch.Field[inbound.Settings] {
	if s == nil {
		return patch.Keep[inbound.Settings]()
	}
	return patch.Set(s)
}

func senderConnection(in *ConfigInput) *int64 {
	if in == nil {
		return nil
	}
	if cfg := in.SMTP; cfg != nil && cfg.ConnectionID != 0 {
		return &cfg.ConnectionID
	}
	if cfg := in.Vonage; cfg != nil {
		return &cfg.ConnectionID
	}
	if cfg := in.SES; cfg != nil && cfg.ConnectionID != 0 {
		return &cfg.ConnectionID
	}
	if cfg := in.Telegram; cfg != nil && cfg.ConnectionID != 0 {
		return &cfg.ConnectionID
	}
	return nil
}
func (m *Module) senderConfig(ctx context.Context, kind providerKind, config ConfigInput, plaintext []byte) ([]byte, error) {
	var err error
	if kind.checkConfig != nil {
		if plaintext, err = kind.checkConfig(m, ctx, plaintext); err != nil {
			return nil, err
		}
	}
	if cfg := config.SES; cfg != nil && cfg.ConnectionID != 0 {
		plaintext, err = withoutSESCredentials(plaintext)
		if err != nil {
			return nil, err
		}
	}
	if cfg := config.SMTP; cfg != nil && cfg.ConnectionID != 0 {
		plaintext, err = withoutSMTPCredentials(plaintext)
		if err != nil {
			return nil, err
		}
	}

	return plaintext, nil
}
func (m *Module) authorizeEmailSender(ctx context.Context, ts *ent.Scoped, config ConfigInput, inb inboundSide) error {
	if cfg := config.SMTP; cfg != nil && cfg.ConnectionID != 0 {
		if err := m.validateSMTPConnection(ctx, ts, cfg.ConnectionID, inb.adapter); err != nil {
			return err
		}
	}
	if cfg := config.SES; cfg != nil && cfg.ConnectionID != 0 {
		if _, err := m.accounts.AuthorizeSES(ctx, ts, cfg.ConnectionID, false); err != nil {
			return err
		}
	}

	return nil
}
func (m *Module) connectNewSender(ctx context.Context, ts *ent.Scoped, hook *hookLink, config ConfigInput, c connection) (plaintext []byte, undo func(), err error) {
	if hook != nil {
		return hook.connect(m, ctx, ts, c)
	}
	if config.Vonage == nil {
		return c.plaintext, nil, nil
	}
	account, err := m.accounts.AuthorizeSMS(ctx, ts, config.Vonage.ConnectionID, false)
	if err != nil {
		return nil, nil, err
	}
	plaintext, err = m.prepareSMSSender(ctx, ts, 0, account, c.plaintext, c.key)
	return plaintext, nil, err
}

func (m *Module) editSender(ctx context.Context, scope *ent.Scoped, row *ent.Integration, cfg *ConfigInput, inb inboundSide, edit *configEdit) (*int64, error) {
	connectionID := senderConnection(cfg)
	if cfg != nil && cfg.Vonage != nil {
		if err := m.claimEditedSender(ctx, scope, row, *connectionID, edit); err != nil {
			return nil, err
		}
	}
	if row.Provider == providers.SMTP {
		activeConnection := cmp.Or(connectionID, row.ConnectionID)
		adapter := row.InboundAdapter
		if inb.apply {
			adapter = inb.adapter
		}
		if activeConnection != nil && (connectionID != nil || inb.apply) {
			if err := m.validateSMTPConnection(ctx, scope, *activeConnection, adapter); err != nil {
				return nil, err
			}
		}
	}

	return connectionID, nil
}

func (m *Module) claimEditedSender(ctx context.Context, scope *ent.Scoped, row *ent.Integration, connectionID int64, edit *configEdit) error {
	account, err := m.accounts.AuthorizeSMS(ctx, scope, connectionID, false)
	if err != nil {
		return err
	}
	if edit.sealed != nil {
		raw, err := m.cipher.Decrypt(*edit.sealed)
		if err != nil {
			return err
		}
		raw, err = m.prepareSMSSender(ctx, scope, row.ID, account, raw, row.IngestKey)
		if err != nil {
			return err
		}
		value, err := m.cipher.Encrypt(raw)
		if err != nil {
			return err
		}
		edit.sealed = &value
	}
	return nil
}

func (m *Module) validateNewSender(ctx context.Context, s *ent.Scoped, config ConfigInput, managed *connections.PreparedManagedVonage) error {
	cfg := config.Vonage
	if cfg == nil || managed != nil {
		return nil
	}
	return m.accounts.ValidateVonageSender(ctx, s, cfg.ConnectionID, connections.VonageSenderOptions{From: cfg.From, Dependencies: cfg.Dependencies})
}

func saveNewSender(ctx context.Context, ts *ent.Scoped, create *ent.IntegrationScopedCreate, kind providerKind) (*ent.Integration, error) {
	var row *ent.Integration
	if err := constraints.Write(ctx, ts, func() (err error) {
		row, err = create.Save(ctx)
		return err
	}); err != nil {
		return nil, err
	}
	// What the provider says about it lives beside it (ADR 0168).
	state, err := ts.IntegrationProviderState().Create().
		SetIntegrationID(row.ID).
		SetNillableProviderMaxPerSecond(kind.perSecond).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	row.Edges.ProviderState = state

	return row, nil
}
