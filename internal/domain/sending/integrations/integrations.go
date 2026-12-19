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
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/handler"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/ses"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smsroute"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smtp"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram"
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
	bus              *events.Bus
	cipher           *secrets.Cipher
	catalog          *messaging.Catalog
	providerCatalog  *providercatalog.Module
	accounts         *connections.Module
	smsCallbacks     providerexec.SMSCallbackConfigurer
	telegramWebhooks *telegram.Webhooks
	// handler passes a callback to its adapter's VerifyCallback (ADR 0254, ADR 0319).
	handler *handler.Handler
	appURL  origin.Origin
	confirm Confirmer
	chats   *bindings.Chats
	limits  *providerlimit.Module
	now     func() time.Time
}

// New builds the module. adapters is the Instance's Inbound adapters, appURL the public origin the
// hook URLs are built from, confirm performs an adapter's confirm action (WebConfirmer; a test's
// stand-in records it), limits the Provider limit's reads the 24-hour usage comes from, chats
// stores Start tokens, and now is the Instance clock a quota lookup is read against.
func New(bus *events.Bus, cipher *secrets.Cipher, catalog *messaging.Catalog, handler *handler.Handler, appURL origin.Origin, confirm Confirmer, limits *providerlimit.Module, chats *bindings.Chats, accounts *connections.Module, now func() time.Time, smsCallbacks providerexec.SMSCallbackConfigurer, providerCatalog *providercatalog.Module, telegramWebhooks *telegram.Webhooks) *Module {
	return &Module{
		bus: bus, cipher: cipher, catalog: catalog, handler: handler, appURL: appURL, confirm: confirm,
		limits: limits, chats: chats, accounts: accounts, now: now, smsCallbacks: smsCallbacks, providerCatalog: providerCatalog, telegramWebhooks: telegramWebhooks,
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

// SMTPConfig and SESConfig are the write-side provider settings: the Connection that holds the
// account's credentials, and what the sender adds to it.
type (
	// InboxConfig is the Test inbox's settings: it has none.
	InboxConfig struct{}

	SMTPConfig struct {
		ConnectionID int64
		From         string
		FromName     string
	}
	SESConfig struct {
		ConnectionID int64
		From         string
		FromName     string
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
	SMS      *SMSConfig
	Generic  *GenericConfig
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
	// Inbound is the Inbound adapter to read callbacks with, and its settings (ADR 0254); the zero
	// value names none.
	Inbound inbound.Input
}

// UpdateInput is a patch of an Integration: a field that keeps leaves the stored value. A Provider
// limit clears to no limit. An absent Config leaves the stored one as it is. Name, Enabled, IsDefault
// and Config cannot be cleared.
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
	Inbound       patch.Field[inbound.Input]
	RetireSecrets bool
}

// Create validates and stores an Integration, sealing its credentials, and answers its View.
func (m *Module) Create(ctx context.Context, s *ent.Scoped, in CreateInput) (View, error) {
	return m.create(ctx, s, in, nil, nil)
}

func (m *Module) create(ctx context.Context, s *ent.Scoped, in CreateInput, managed *connections.PreparedManagedVonage, setup *senderSetup) (View, error) {
	if err := checkProviderLimit(in.MaxPerSecond, in.MaxPerDay); err != nil {
		return View{}, err
	}
	provider, channel, plaintext, err := m.encode(ctx, s, in.Config)
	if err != nil {
		return View{}, err
	}
	kind, err := kindOf(provider)
	if err != nil {
		return View{}, err
	}
	config, err := kind.redact(plaintext)
	if err != nil {
		return View{}, err
	}
	name, err := validation.Name(cmp.Or(strings.TrimSpace(in.Name), defaultName(config)))
	if err != nil {
		return View{}, err
	}
	if err := m.validateNewSender(ctx, s, in.Config, managed); err != nil {
		return View{}, err
	}
	if err := kind.requireLimit(plaintext, in.MaxPerSecond, in.MaxPerDay); err != nil {
		return View{}, err
	}
	plaintext, err = m.senderConfig(ctx, kind, in.Config, plaintext)
	if err != nil {
		return View{}, err
	}
	enabled := lo.FromPtrOr(in.Enabled, true)
	adapter, settings := kind.adapters.created(in.Inbound)
	providerID, err := m.providerOf(ctx, s, provider, senderConnection(&in.Config), in.Config.Generic)
	if err != nil {
		return View{}, err
	}
	inb, err := m.sealInbound(ctx, nil, inboundChange{adapter: setIf(adapter), provider: providerID})
	if err != nil {
		return View{}, err
	}
	key := credentials.GenerateIngestKey()
	var undo func()

	var row *ent.Integration
	insert := func(ts *ent.Scoped, q events.Enqueuer, resolveDefault func() (bool, error)) error {
		if err := m.authorizeEmailSender(ctx, ts, in.Config, inb); err != nil {
			return err
		}
		c := connection{plaintext: plaintext, connectionID: senderConnection(&in.Config), key: &key, settings: settings, enabled: enabled, setup: setup}
		connected, release, err := m.connectNewSender(ctx, ts, kind.hook, in.Config, c)
		if err != nil {
			return err
		}
		if setup != nil && setup.marked && !setup.remoteAllowed {
			return errSenderUnconfirmed
		}
		undo = release
		isDefault, err := resolveDefault()
		if err != nil {
			return err
		}
		sealed, err := m.cipher.Encrypt(connected)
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
		if err := m.discoverQuota(ctx, q, row); err != nil {
			return err
		}
		if setup != nil {
			return m.accounts.FinishSenderSetup(ctx, ts, setup.attempt, connections.FinishSenderSetupInput{SenderID: &row.ID})
		}
		return nil
	}
	err = m.writeSender(ctx, s, senderWrite{
		input: &in, provider: provider, channel: channel, managed: managed, setup: setup,
	}, insert)
	if err != nil {
		if undo != nil && setup == nil {
			// The provider was pointed at a hook that was never saved.
			undo()
		}
		return View{}, err
	}
	if setup != nil {
		setup.outcome.State = connections.SetupConnected
		setup.outcome.SenderID = &row.ID
		return View{}, nil
	}
	return m.viewOf(ctx, s, row)
}

type senderWrite struct {
	input    *CreateInput
	provider providers.Provider
	channel  channels.Channel
	managed  *connections.PreparedManagedVonage
	setup    *senderSetup
}

// writeSender holds the Workspace lock while choosing the default and committing the sender.
// A Test inbox that does not request the default needs only its own transaction.
func (m *Module) writeSender(ctx context.Context, s *ent.Scoped, plan senderWrite, insert func(*ent.Scoped, events.Enqueuer, func() (bool, error)) error) error {
	if plan.input.IsDefault || plan.provider != providers.Inbox {
		// Choose the first Integration under the same Workspace lock that serializes new defaults
		// with promotions and deletions (ADR 0108).
		write := func() error {
			return m.bus.WithinWorkspaceLockEnqueueTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher, q events.Enqueuer) error {
				if plan.managed != nil {
					account, err := m.accounts.InsertManagedVonage(ctx, wl, plan.managed)
					if err != nil {
						return err
					}
					plan.input.Config.SMS.ConnectionID = account.ID
				}
				err := insert(wl.Scope(), q, func() (bool, error) {
					return prepareDefault(ctx, wl, plan.provider, plan.channel, plan.input.IsDefault)
				})
				if errors.Is(err, errSenderRemotePlanned) {
					return nil
				}
				return err
			})
		}
		err := write()
		if err == nil && plan.setup != nil && plan.setup.planned {
			// The first transaction committed only the intent. Reacquire the Provider claim
			// before applying it and committing the sender with its outcome.
			plan.setup.marked = true
			err = write()
		}
		return err
	}
	return m.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher, q events.Enqueuer) error {
		return insert(ts, q, func() (bool, error) { return false, nil })
	})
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
		providerID, err := m.ProviderOf(ctx, wl.Scope(), row)
		if err != nil {
			return err
		}
		inb, err := m.sealInbound(ctx, row, inboundChange{
			adapter: in.Inbound, retireSecrets: in.RetireSecrets, provider: providerID,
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
// none. What the provider says of the config is asked anew (senderConfig).
func (m *Module) sealEditedConfig(ctx context.Context, scope *ent.Scoped, kind providerKind, row *ent.Integration, cfg *ConfigInput) (*string, error) {
	if cfg == nil {
		return nil, nil
	}
	provider, _, plaintext, err := m.marshal(ctx, scope, *cfg)
	if err != nil {
		return nil, err
	}
	if provider != row.Provider {
		return nil, refuse(fieldname.Config, i18n.ErrorsIntegrationKindMismatch, nil)
	}
	if route := cfg.SMS; route != nil {
		// The sender's own refusal names its field, so it comes before the general check.
		if err := m.accounts.ValidateSender(ctx, scope, route.ConnectionID, connections.SMSSenderOptions{Settings: route.Settings}); err != nil {
			return nil, err
		}
	}
	if cfg.Generic != nil {
		if err := m.refuseGenericChange(row, *cfg.Generic); err != nil {
			return nil, err
		}
	} else if err := m.validate(provider, plaintext); err != nil {
		return nil, err
	}
	if plaintext, err = m.senderConfig(ctx, kind, *cfg, plaintext); err != nil {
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
			upd.ClearInboundAdapter().ClearInboundSettingsEncrypted()
		} else {
			upd.SetInboundAdapter(*inb.adapter).SetInboundSettingsEncrypted(*inb.sealed)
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
// work of the job ReleaseWebhookArgs, queued by the deletion; id is the Integration the job names,
// read here in s (one erased since is nothing to release), and a kept one or one of another provider holds what it holds, so nothing is released.
// Nor is a bot connected again since, which a kept Integration of any Workspace now holds: deleting
// its webhook would take the new Integration's (ADR 0145). An error checking the claim is
// returned for the job to retry.
func (m *Module) ReleaseWebhook(ctx context.Context, s *ent.Scoped, id int64) error {
	row, err := m.Get(ctx, s, id)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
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
func (m *Module) encode(ctx context.Context, s *ent.Scoped, in ConfigInput) (providers.Provider, channels.Channel, []byte, error) {
	provider, channel, plaintext, err := m.marshal(ctx, s, in)
	if err != nil {
		return "", "", nil, err
	}
	if in.Telegram == nil && in.Generic == nil {
		if err := m.validate(provider, plaintext); err != nil {
			return "", "", nil, err
		}
	}
	return provider, channel, plaintext, nil
}

// marshal derives the provider and channel of a config and returns its cleartext JSON, its text
// trimmed. An email config carries its Connection's credentials, for validate and senderConfig to
// check it with; a Telegram one is empty, as its bot is read when it connects.
func (m *Module) marshal(ctx context.Context, s *ent.Scoped, in ConfigInput) (providers.Provider, channels.Channel, []byte, error) {
	switch {
	case in.SMTP != nil:
		c := in.SMTP
		account, err := m.accounts.AuthorizeSMTP(ctx, s, c.ConnectionID, false)
		if err != nil {
			return "", "", nil, err
		}
		from, err := parseFrom(c.From)
		if err != nil {
			return "", "", nil, err
		}
		plaintext, err := json.Marshal(smtp.Config{
			ExecutorProvider: account.Provider, Host: strings.TrimSpace(account.Host), Port: account.Port,
			Username: strings.TrimSpace(account.Username), Password: account.Password,
			From: from, FromName: strings.TrimSpace(c.FromName),
		})
		return providers.SMTP, providers.SMTP.Channel(), plaintext, err
	case in.SES != nil:
		c := in.SES
		account, err := m.accounts.AuthorizeSES(ctx, s, c.ConnectionID, false)
		if err != nil {
			return "", "", nil, err
		}
		set := strings.TrimSpace(c.ConfigurationSet)
		if err := validConfigurationSet(set); err != nil {
			return "", "", nil, err
		}
		from, err := parseFrom(c.From)
		if err != nil {
			return "", "", nil, err
		}
		plaintext, err := json.Marshal(ses.Config{
			Region: strings.TrimSpace(account["region"]), AccessKeyID: strings.TrimSpace(account["accessKeyId"]),
			SecretAccessKey: account["secretAccessKey"], From: from, FromName: strings.TrimSpace(c.FromName),
			Endpoint: strings.TrimSpace(account["endpoint"]), ConfigurationSet: set,
		})
		return providers.SES, providers.SES.Channel(), plaintext, err
	case in.Inbox != nil:
		return providers.Inbox, providers.Inbox.Channel(), []byte("{}"), nil
	case in.SMS != nil:
		plaintext, err := json.Marshal(smsroute.Config{Settings: connections.SMSSenderOptions{Settings: in.SMS.Settings}.Trimmed()})
		return providers.SMS, providers.SMS.Channel(), plaintext, err
	case in.Telegram != nil:
		return providers.Telegram, providers.Telegram.Channel(), []byte("{}"), nil
	case in.Generic != nil:
		return m.marshalGeneric(ctx, s, *in.Generic)
	}
	return "", "", nil, configError(errUnknownProvider)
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
	case providers.Inbox, providers.Telegram, providers.SMS, providers.Generic:
		// A Test inbox has no fields, and a bot's, an account's or a generic sender's are checked
		// with its provider.
	}
	return nil
}

// requiredField refuses a config field that is shorter than the contract's minimum, as a blank
// one, on that field.
func requiredField(field, value string, minLength int) error {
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

// defaultName is what an Integration created without a name is called: after where it sends from.
func defaultName(c RedactedConfig) string {
	switch {
	case c.SMTP != nil:
		return c.SMTP.Host
	case c.SES != nil:
		if u, err := url.Parse(c.SES.Endpoint); err == nil && u.Host != "" {
			return u.Host
		}
		return "Amazon SES (" + c.SES.Region + ")"
	case c.Inbox != nil:
		return "Test inbox"
	case c.Telegram != nil:
		return "Telegram bot"
	case c.SMS != nil:
		return "SMS (" + c.SMS.Settings[providers.SMSSenderSetting] + ")"
	case c.Generic != nil:
		return cmp.Or(c.Generic.Address, string(c.Generic.ProviderID))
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

// configError is a provider config the catalog refuses, worded by the catalog's own reason.
func configError(err error) error {
	return refuse(fieldname.Config, i18n.ErrorsIntegrationConfigInvalid, map[string]any{detailKey: err.Error()})
}

// RedactedConfig is the read-side provider config: no password, no secret key.
type RedactedConfig struct {
	SMTP     *RedactedSMTP
	SES      *RedactedSES
	Inbox    *RedactedInbox
	Telegram *RedactedTelegram
	SMS      *SMSConfig
	Generic  *RedactedGeneric
}

type (
	// RedactedInbox is the Test inbox's config: it has no field.
	RedactedInbox struct{}

	RedactedSMTP struct {
		ConnectionID     int64
		ExecutorProvider providers.ID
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
	if cfg.Generic != nil {
		cfg.Generic.ConnectionID = row.ConnectionID
	}
	if err == nil && cfg.SMS != nil {
		if row.ConnectionID == nil {
			return RedactedConfig{}, messaging.ErrUnusableConfig
		}
		cfg.SMS.ConnectionID = *row.ConnectionID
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
func setIf(in inbound.Input) patch.Field[inbound.Input] {
	if in.Adapter == "" {
		return patch.Keep[inbound.Input]()
	}
	return patch.Set(in)
}

func senderConnection(in *ConfigInput) *int64 {
	switch {
	case in == nil:
		return nil
	case in.SMTP != nil:
		return &in.SMTP.ConnectionID
	case in.SMS != nil:
		return &in.SMS.ConnectionID
	case in.SES != nil:
		return &in.SES.ConnectionID
	case in.Telegram != nil:
		return &in.Telegram.ConnectionID
	case in.Generic != nil:
		return in.Generic.ConnectionID
	}
	return nil
}

// senderConfig is the config to store of a checked one: with what the provider says of it recorded
// (kind.checkConfig: an SES config's configuration set), and without the credentials its Connection
// holds.
func (m *Module) senderConfig(ctx context.Context, kind providerKind, config ConfigInput, plaintext []byte) ([]byte, error) {
	var err error
	if kind.checkConfig != nil {
		if plaintext, err = kind.checkConfig(m, ctx, plaintext); err != nil {
			return nil, err
		}
	}
	switch {
	case config.SES != nil:
		return withoutSESCredentials(plaintext)
	case config.SMTP != nil:
		return withoutSMTPCredentials(plaintext)
	}
	return plaintext, nil
}
func (m *Module) authorizeEmailSender(ctx context.Context, ts *ent.Scoped, config ConfigInput, inb inboundSide) error {
	if cfg := config.SMTP; cfg != nil {
		if err := m.validateSMTPConnection(ctx, ts, cfg.ConnectionID, inb.adapter); err != nil {
			return err
		}
	}
	if cfg := config.SES; cfg != nil {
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
	if config.SMS == nil {
		return c.plaintext, nil, nil
	}
	account, err := m.accounts.AuthorizeSMS(ctx, ts, config.SMS.ConnectionID, false)
	if err != nil {
		return nil, nil, err
	}
	plaintext, err = m.prepareSMSSender(ctx, ts, 0, account, c.plaintext, c.key, c.setup)
	return plaintext, nil, err
}

func (m *Module) editSender(ctx context.Context, scope *ent.Scoped, row *ent.Integration, cfg *ConfigInput, inb inboundSide, edit *configEdit) (*int64, error) {
	connectionID := senderConnection(cfg)
	if cfg != nil && cfg.SMS != nil {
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
		raw, err = m.prepareSMSSender(ctx, scope, row.ID, account, raw, &row.IngestKey, nil)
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
	cfg := config.SMS
	if cfg == nil || managed != nil {
		return nil
	}
	return m.accounts.ValidateSender(ctx, s, cfg.ConnectionID, connections.SMSSenderOptions{Settings: cfg.Settings})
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
