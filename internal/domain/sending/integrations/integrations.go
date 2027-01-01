// Package integrations is the domain module of a Workspace's sending-provider Integrations:
// config validation, credential sealing, the default-per-channel rule, the provider's send quota
// stored on the row and the View every surface answers with (the redacted config and Inbound adapter, the
// hook URL and the Provider limit). /ui and /api only map it, so the two surfaces cannot diverge
// on how a credential is stored, what is refused or what is shown. Deleting one is the use case
// internal/usecase/integrationdeletion, which checks its Live use first (ADR 0102).
//
// Handlers hand in a *scoped.Scoped and domain-typed input (not their DTOs) and get back
// the View or a domain error: a validation refusal (a 400), ErrDefaultConflict (a 409), or
// ErrNotFound for an unknown id.
package integrations

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/optional"

	providerexec "github.com/getsphericon/integrations"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerhook"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains/domaincheck"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/newsender"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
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

// errAccountPaused refuses a sender created on a paused Connection, or moved to one.
var errAccountPaused = validation.Conflict("integrations: account paused", i18n.ErrorsIntegrationAccountPaused)

// The unique constraints of the Integrations (ADR 0106): one default per channel is refused; the
// ingest key is random.
var constraints = db.Declare(
	db.Refusal("integration_workspace_id_channel", ErrDefaultConflict),
	db.Fault("integrations_ingest_key_key", "an ingest key is random (credentials.GenerateIngestKey)"),
	db.Fault("integration_key_rotations_previous_ingest_key_key", "a previous ingest key was an ingest key, which is random (RotateKey)"),
	db.Fault("integration_provider_state_integration_id_key", "a provider state is made once, with its Integration (Create)"),
)

// RefreshQuotaArgs is the job that reads one Connection's provider send quota and standing (ADR
// 0023, ADR 0327); the job runner works it (internal/jobs).
type RefreshQuotaArgs struct {
	jobkind.Workspace

	ConnectionID int64 `json:"connection_id"`
}

// Kind is the job's kind in the queue.
func (RefreshQuotaArgs) Kind() string { return "connection_quota_refresh" }

// ReleaseWebhookArgs is the job that lets the Provider of a deleted Integration go of its hook URL
// (ReleaseWebhook), queued in the deletion's transaction (ADR 0145) so that it runs iff
// the deletion commits; the job runner works it (internal/jobs).
type ReleaseWebhookArgs struct {
	jobkind.Workspace

	IntegrationID int64 `json:"integration_id"`
}

// Kind is the job's kind in the queue.
func (ReleaseWebhookArgs) Kind() string { return "integration_webhook_release" }

// Module manages Integrations, their configuration and their provider hook lifecycle.
type Module struct {
	bus             *events.Bus
	cipher          *secrets.Cipher
	providerCatalog *providercatalog.Module
	connections     *connections.Module
	hooks           *providerhook.Client
	ingestURL       origin.Origin
	now             func() time.Time
}

// Config is what Integration management is set up with beside its modules and the clock.
type Config struct {
	// Hooks points a provider at an Integration's hook.
	Hooks providerexec.HookConfigurer
	// IngestURL is the public origin of hook URLs.
	IngestURL origin.Origin
}

// New builds Integration management. The clock counts a Key rotation's overlap.
func New(bus *events.Bus, cipher *secrets.Cipher, accounts *connections.Module, catalog *providercatalog.Module, now func() time.Time, cfg Config) *Module {
	return &Module{bus: bus, cipher: cipher, connections: accounts, providerCatalog: catalog, hooks: providerhook.New(cfg.Hooks), ingestURL: cfg.IngestURL, now: now}
}

// SealedConfig is the sealed settings of the Integration id as they stand now, a deleted one's
// among them: what a send reads again when its account was rewritten beside it (ADR 0349).
func (m *Module) SealedConfig(ctx context.Context, s *scoped.Scoped, id int64) (string, error) {
	row, err := s.Integration().QueryWithDiscarded().Where(integration.ID(id)).Select(integration.FieldConfigEncrypted).Only(ctx)
	if err != nil {
		return "", err
	}
	return row.ConfigEncrypted, nil
}

// Get returns one Integration of the Workspace, with its provider state (ADR 0168). An unknown id
// is ErrNotFound.
func (m *Module) Get(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Integration, error) {
	return get(ctx, s, id)
}

func get(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Integration, error) {
	row, err := withStateByID(ctx, s, id)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	return row, nil
}

// editable returns the Integration of the id for its owner to change. A deleted one is read, never
// changed (ADR 0100): it is ErrNotFound, as an unknown id is.
func (m *Module) editable(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Integration, error) {
	row, err := m.Get(ctx, s, id)
	if err != nil {
		return nil, err
	}
	if err := refuseDiscarded(row); err != nil {
		return nil, err
	}
	return row, nil
}

// ConfigInput carries exactly one provider's settings.
type ConfigInput struct {
	Generic *GenericConfig
}

// CreateInput is a new Integration. A blank Name names it after where it sends from (defaultName).
// Enabled defaults to true when nil. The first Integration of a
// Channel is its default whatever IsDefault says, but a sender of a Built-in provider.
type CreateInput struct {
	Name      string
	Enabled   *bool
	IsDefault bool
	Config    ConfigInput
	// Inbound is the Inbound adapter to read callbacks with, and its settings (ADR 0254); the zero
	// value names none.
	Inbound inbound.Input
}

// UpdateInput is a patch of an Integration: a field that keeps leaves the stored value. An absent Config leaves the stored one as it is. Name, Enabled, IsDefault
// and Config cannot be cleared.
type UpdateInput struct {
	// Revision is the Integration's revision the edit was made on (ADR 0119); nil names none, and
	// the last write wins (ADR 0205).
	Revision  *int64
	Name      patch.Field[string]
	Enabled   patch.Field[bool]
	IsDefault patch.Field[bool]
	Config    patch.Field[ConfigInput]
	// Inbound sets the Inbound adapter and its settings in full, or clears it; RetireSecrets drops
	// the retiring value of every rotating secret (see sealInbound).
	Inbound       patch.Field[inbound.Input]
	RetireSecrets bool
}

// Create validates and stores an Integration, sealing its credentials, and answers its View.
func (m *Module) Create(ctx context.Context, s *scoped.Scoped, in CreateInput) (View, error) {
	return m.create(ctx, s, in, nil)
}

// createOnAccount stores the sender with the account it sends through, which the same transaction
// inserts.
func (m *Module) createOnAccount(ctx context.Context, s *scoped.Scoped, in CreateInput, account *connections.PreparedAccount) (View, error) {
	in.Config = withPendingAccount(in.Config, account)
	return m.create(ctx, s, in, account)
}

func (m *Module) create(ctx context.Context, s *scoped.Scoped, in CreateInput, account *connections.PreparedAccount) (View, error) {
	if account == nil {
		if _, err := m.rewriteAccount(ctx, s, senderConnection(&in.Config)); err != nil {
			return View{}, err
		}
	}
	// Every question to the Provider is asked here, before the transaction that may hold the
	// Workspace lock, so a slow answer holds up no other write; what it was asked with is compared
	// again inside the transaction.
	var basis *connections.OpenedAccount
	if account == nil {
		var err error
		if basis, err = m.accountBasis(ctx, s, senderConnection(&in.Config)); err != nil {
			return View{}, err
		}
	}
	channel, plaintext, err := m.marshal(ctx, s, in.Config)
	if err != nil {
		return View{}, err
	}
	kind, err := m.genericKind(ctx, in.Config.Generic.ProviderID, channel)
	if err != nil {
		return View{}, err
	}
	config, err := redactGeneric(plaintext)
	if err != nil {
		return View{}, err
	}
	name, err := validation.Name(cmp.Or(strings.TrimSpace(in.Name), defaultName(config)))
	if err != nil {
		return View{}, err
	}
	enabled := lo.FromPtrOr(in.Enabled, true)
	adapter, settings := kind.adapters.created(in.Inbound)
	providerID := in.Config.Generic.ProviderID
	inb, err := m.sealInbound(ctx, nil, inboundChange{adapter: setIf(adapter), provider: providerID})
	if err != nil {
		return View{}, err
	}
	use, err := m.providerCatalog.SenderUse(ctx, providerID, channel)
	if err != nil {
		return View{}, err
	}
	// Refused before the Provider is asked for more, and again by the insert.
	if err := m.refuseSenderOn(ctx, s, use, senderConnection(&in.Config), 0); err != nil {
		return View{}, err
	}
	if enabled {
		if err := m.requireNewSender(ctx, s, channel, senderConnection(&in.Config), account); err != nil {
			return View{}, err
		}
	}
	key := credentials.GenerateIngestKey()
	c := connection{plaintext: plaintext, connectionID: senderConnection(&in.Config), key: &key, settings: settings, enabled: enabled}
	connected, hook, err := m.connectNewSender(ctx, s, kind.hooked, in.Config, c, account)
	if err != nil {
		return View{}, err
	}

	var row *ent.Integration
	insert := func(ts *scoped.Scoped, resolveDefault func() (bool, error)) error {
		if err := m.refuseSenderOn(ctx, ts, use, senderConnection(&in.Config), 0); err != nil {
			return err
		}
		if err := m.requireSameAccount(ctx, ts, basis); err != nil {
			return err
		}
		if err := m.requireAccountVersion(ctx, ts, senderConnection(&in.Config), plaintext); err != nil {
			return err
		}
		if err := m.claimSender(ctx, ts, 0, connected); err != nil {
			return err
		}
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
			SetConfigEncrypted(sealed).
			SetIngestKey(key).
			SetNillableInboundAdapter(inb.adapter).
			SetEnabled(enabled).
			SetIsDefault(isDefault)
		create.SetNillableConnectionID(senderConnection(&in.Config))
		if inb.sealed != nil {
			create.SetInboundSettingsEncrypted(*inb.sealed)
		}
		row, err = saveNewSender(ctx, ts, create)
		if err != nil {
			return err
		}
		if err := m.reportRate(ctx, ts, row.ConnectionID, kind.perSecond); err != nil {
			return err
		}
		return m.discoverQuota(ctx, ts, row)
	}
	err = m.writeSender(ctx, s, senderWrite{
		input: &in, channel: channel, builtIn: use.BuiltIn, account: account, address: config.Generic.Address,
	}, insert)
	if err != nil {
		// The provider was pointed at a hook that was never saved.
		m.undoHook(ctx, s, 0, hook)
		return View{}, err
	}
	return m.viewOf(ctx, s, m.setWhatsAppCallbacks(ctx, s, row))
}

type senderWrite struct {
	address string
	input   *CreateInput
	channel channels.Channel
	// builtIn is a sender of a Built-in provider: its Provider has no Connection to give it.
	builtIn bool
	// account is the account the sender sends through when this write inserts it too.
	account *connections.PreparedAccount
}

// writeSender holds the Workspace lock while choosing the default and committing the sender.
// A sender of a Built-in provider that does not request the default needs only its own transaction.
func (m *Module) writeSender(ctx context.Context, s *scoped.Scoped, plan senderWrite, insert func(*scoped.Scoped, func() (bool, error)) error) error {
	if plan.input.IsDefault || !plan.builtIn {
		// Choose the first Integration under the same Workspace lock that serializes new defaults
		// with promotions and deletions (ADR 0108).
		return m.bus.WithinWorkspaceLockTx(ctx, s, func(wl *scoped.WorkspaceLocked) error {
			if plan.account != nil {
				account, err := m.connections.InsertAccount(ctx, wl, plan.account)
				if err != nil {
					return err
				}
				plan.input.Config.Generic.ConnectionID = &account.ID
			}
			return insert(wl.Scope(), func() (bool, error) {
				makeDefault, err := prepareDefault(ctx, wl, plan.builtIn, plan.channel, plan.input.IsDefault)
				// The first real sender becomes the default automatically, before DNS
				// verification (ADR 0298). An explicit replacement moves live work.
				if err != nil || !makeDefault || plan.builtIn || !plan.input.IsDefault {
					return makeDefault, err
				}
				switch plan.channel {
				case channels.Email:
					return true, requireFrom(ctx, wl, plan.address, plan.input.Name)
				case channels.SMS, channels.Telegram, channels.WhatsApp:
				}
				return true, nil
			})
		})
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return insert(ts, func() (bool, error) { return false, nil })
	})
}

// requireSealedVersion is requireAccountVersion for a config an edit writes, none where it writes none.
func (m *Module) requireSealedVersion(ctx context.Context, s *scoped.Scoped, account *int64, sealed *string) error {
	if sealed == nil {
		return nil
	}
	plaintext, err := m.cipher.Decrypt(*sealed)
	if err != nil {
		return err
	}
	return m.requireAccountVersion(ctx, s, account, plaintext)
}

// Update applies a partial edit and answers the View of the result. An unknown id, or a deleted
// Integration's, is ErrNotFound. An edit made on a revision the Integration has moved past is
// ErrRevisionChanged (ADR 0119): refused before a provider is asked anything about new
// credentials, and again by the write, which is conditional on it.
func (m *Module) Update(ctx context.Context, s *scoped.Scoped, id int64, in UpdateInput) (View, error) {
	row, err := m.editableRevision(ctx, s, id, in.Revision)
	if err != nil {
		return View{}, err
	}
	kind, err := m.kindOfRow(ctx, row)
	if err != nil {
		return View{}, err
	}

	// Validate and collect the changes up front so a refusal short-circuits before the
	// transaction opens.
	if cfg := in.Config.Ptr(); cfg != nil {
		row, in.Revision, err = m.rewriteBeforeEdit(ctx, s, row, cmp.Or(senderConnection(cfg), row.ConnectionID), in.Revision)
		if err != nil {
			return View{}, err
		}
	}

	var name *string
	if raw, ok := in.Name.Get(); ok {
		n, err := validation.Name(raw)
		if err != nil {
			return View{}, err
		}
		name = &n
	}
	if err := kind.adapters.fitsWrite(in.Inbound); err != nil {
		return View{}, err
	}
	var edit configEdit

	asked, err := m.askAboutEdit(ctx, s, kind, row, in)
	if err != nil {
		return View{}, err
	}

	// The save holds the Workspace's lock (ADR 0108): a promotion to default and a new config, which
	// may change the From its sends go out with, move Live use, which the Removal check of a deletion
	// reads under the lock. A deletion that holds it first leaves no row to edit.
	var updated *ent.Integration
	promote, _ := in.IsDefault.Get()
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(wl *scoped.WorkspaceLocked) error {
		// Reload under the Workspace lock so key and webhook state describe the same revision.
		var err error
		row, err = m.editableRevision(ctx, wl.Scope(), id, in.Revision)
		if err != nil {
			return err
		}
		if err := m.requireStillAsked(ctx, wl.Scope(), asked, row); err != nil {
			return err
		}
		edit, err = m.prepareConfigEdit(kind, row, in, asked)
		if err != nil {
			return err
		}
		providerID, err := providerOf(m.cipher, row)
		if err != nil {
			return err
		}
		inb, err := m.sealInbound(ctx, row, inboundChange{
			adapter: in.Inbound, retireSecrets: in.RetireSecrets, provider: providerID,
		})
		if err != nil {
			return err
		}
		connectionID, err := m.editSender(ctx, wl.Scope(), row, in.Config.Ptr(), asked)
		if err != nil {
			return err
		}
		sealed := edit.sealed
		if err := m.requireSealedVersion(ctx, wl.Scope(), cmp.Or(connectionID, row.ConnectionID), sealed); err != nil {
			return err
		}
		updated, err = m.saveEdit(ctx, wl, row, in.Revision, promote, func(upd *scoped.IntegrationScopedUpdateOne) {
			applyEdit(upd, in, name, sealed, inb)
			optional.Set(connectionID, upd.SetConnectionID)
		})
		if err != nil {
			return err
		}
		if edit.connected {
			if err := m.reportRate(ctx, wl.Scope(), updated.ConnectionID, kind.perSecond); err != nil {
				return err
			}
		}
		if err := saveSender(ctx, wl.Scope(), updated.ID, sealed != nil); err != nil {
			return err
		}
		// A sender read on its own is read again after any save, which lifted its refusal (ADR 0403).
		if sealed == nil && !readsSenders(updated.Channel) {
			return nil
		}
		// A new endpoint: what the provider allows may have changed.
		return m.discoverQuota(ctx, wl.Scope(), updated)
	})
	if err != nil {
		m.undoHook(ctx, s, id, asked.hook)
		return View{}, err
	}
	if edit.afterCommit != nil {
		edit.afterCommit(ctx, s, updated)
	}
	if in.Config.Ptr() != nil {
		updated = m.setWhatsAppCallbacks(ctx, s, updated)
	}
	return m.viewOf(ctx, s, updated)
}

// rewriteBeforeEdit brings the stored settings of the account an edit of row writes to its current
// version, and answers the sender and the revision the edit is then made on: the rewrite moves both
// the config and the revision of the sender the caller read.
func (m *Module) rewriteBeforeEdit(ctx context.Context, s *scoped.Scoped, row *ent.Integration, account, revision *int64) (*ent.Integration, *int64, error) {
	moved, err := m.rewriteAccount(ctx, s, account)
	if err != nil || !slices.Contains(moved, row.ID) {
		return row, revision, err
	}
	if revision != nil {
		revision = new(*revision + 1)
	}
	row, err = m.editableRevision(ctx, s, row.ID, revision)
	return row, revision, err
}

func (m *Module) editableRevision(ctx context.Context, s *scoped.Scoped, id int64, revision *int64) (*ent.Integration, error) {
	row, err := m.editable(ctx, s, id)
	if err != nil {
		return nil, err
	}
	if revision != nil && row.Revision != *revision {
		return nil, ErrRevisionChanged
	}
	return row, nil
}

func (m *Module) checkSenderActivation(ctx context.Context, s *scoped.Scoped, row *ent.Integration, in UpdateInput) error {
	enabled := in.Enabled.Or(row.Enabled)
	if !enabled {
		return nil
	}
	id := senderConnection(in.Config.Ptr())
	if movesTo(row, id) {
		return m.requireSenderCapability(ctx, s, row.Channel, id, validation.Nested(fieldname.Config, fieldname.ConnectionID))
	}
	if !row.Enabled {
		return m.requireSenderCapability(ctx, s, row.Channel, row.ConnectionID, fieldname.Enabled)
	}
	return nil
}

// requireNewSender refuses a new enabled sender whose account does not offer its Channel: an account
// the same write inserts answers from what was read to prepare it, any other is asked.
func (m *Module) requireNewSender(ctx context.Context, s *scoped.Scoped, channel channels.Channel, id *int64, account *connections.PreparedAccount) error {
	field := validation.Nested(fieldname.Config, fieldname.ConnectionID)
	if account == nil {
		return m.requireSenderCapability(ctx, s, channel, id, field)
	}
	capability, _ := providercatalog.SenderCapability(channel)
	return account.RequireCapability(capability, field)
}

// askedEdit is what a write of a sender (an edit, a Key rotation, a Member's change of the hook)
// asked the Provider before the Workspace lock was taken, and what it asked about.
type askedEdit struct {
	// read is the sender as it was asked about, nil for a write that asks nothing.
	read  *ent.Integration
	basis *connections.OpenedAccount
	// sealed is the edit's config, validated and sealed, with what the Provider said of an SMS
	// sender's callbacks; nil when it sends none.
	sealed *string
	// connected says that the sender's hook was registered, and claims that the edit's config is of
	// an SMS sender, whose number the save claims.
	connected, claims bool
	// hook takes the registration back if the save does not commit.
	hook *hookRegistration
}

// askAboutEdit asks the Provider every question the edit of row raises, the registration of its hook
// among them, so a slow answer holds up no other write of the Workspace; requireStillAsked compares
// what it was asked about under the lock.
func (m *Module) askAboutEdit(ctx context.Context, s *scoped.Scoped, kind providerKind, row *ent.Integration, in UpdateInput) (askedEdit, error) {
	var asked askedEdit
	// Refused before the Provider is asked anything, and again under the lock (editSender).
	if err := m.refuseMovedSender(ctx, s, row, in.Config.Ptr()); err != nil {
		return askedEdit{}, err
	}
	if in.Config.Ptr() != nil || (in.Enabled.Or(false) && !row.Enabled) {
		basis, err := m.accountBasis(ctx, s, cmp.Or(senderConnection(in.Config.Ptr()), row.ConnectionID))
		if err != nil {
			return askedEdit{}, err
		}
		asked.read, asked.basis = row, basis
	}
	if err := m.checkSenderActivation(ctx, s, row, in); err != nil {
		return askedEdit{}, err
	}
	sealed, err := m.sealEditedConfig(ctx, s, row, in.Config.Ptr())
	if err != nil {
		return askedEdit{}, err
	}
	asked.sealed = sealed
	// The registration is asked last: nothing after it here can refuse the edit and leave it behind.
	if kind.hooked != nil {
		return m.askToReconnect(ctx, s, *kind.hooked, row, in, asked)
	}
	return m.askToSetCallbacks(ctx, s, row, in.Config.Ptr(), asked)
}

// askToReconnect registers the hook of an edit that enables the sender or moves it to another account.
func (m *Module) askToReconnect(ctx context.Context, s *scoped.Scoped, h hooked, row *ent.Integration, in UpdateInput, asked askedEdit) (askedEdit, error) {
	connectionID, _, connects := h.connects(row, in)
	if !connects {
		return asked, nil
	}
	hook, err := h.reconnect(ctx, m, s, row, connectionID, asked.sealed)
	if err != nil {
		return askedEdit{}, err
	}
	asked.connected, asked.hook = true, hook
	return asked, nil
}

// requireStillAsked is ErrRevisionChanged when the sender or its account is no longer what the
// Provider was asked about.
func (m *Module) requireStillAsked(ctx context.Context, s *scoped.Scoped, asked askedEdit, row *ent.Integration) error {
	if asked.read != nil && !sameSender(asked.read, row) {
		return ErrRevisionChanged
	}
	return m.requireSameAccount(ctx, s, asked.basis)
}

func (m *Module) requireSenderCapability(ctx context.Context, s *scoped.Scoped, channel channels.Channel, id *int64, field string) error {
	if id == nil {
		return nil
	}
	capability, ok := providercatalog.SenderCapability(channel)
	if !ok {
		return refuse(field, i18n.ErrorsProviderSetupUnsupported, nil)
	}
	account, err := m.connections.Authorize(ctx, s, *id)
	if err != nil {
		return err
	}
	return m.connections.CheckAuthorization(ctx, account).RequireCapability(capability, field)
}

func (m *Module) prepareConfigEdit(kind providerKind, row *ent.Integration, in UpdateInput, asked askedEdit) (configEdit, error) {
	if kind.hooked != nil {
		return kind.hooked.edit(m, row, in, asked.sealed, asked.connected)
	}
	return configEdit{sealed: asked.sealed}, nil
}

// sameSender reports whether now holds what the Provider was asked about when read was read.
func sameSender(read, now *ent.Integration) bool {
	return read.ConfigEncrypted == now.ConfigEncrypted && read.Enabled == now.Enabled &&
		lo.FromPtr(read.ConnectionID) == lo.FromPtr(now.ConnectionID) && read.IngestKey == now.IngestKey &&
		read.InboundSettingsEncrypted == now.InboundSettingsEncrypted
}

// accountBasis is the authorization of the account id as it stands when the Provider is about to be
// asked about it, for requireSameAccount to compare when the answer is saved. It is nil for no
// account, and for one that opens no authorization: there is nothing to ask with.
func (m *Module) accountBasis(ctx context.Context, s *scoped.Scoped, id *int64) (*connections.OpenedAccount, error) {
	if id == nil {
		return nil, nil
	}
	account, err := m.connections.Authorize(ctx, s, *id)
	if errors.Is(err, connections.ErrNotFound) || errors.Is(err, connections.ErrSettingsUnopened) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &account, nil
}

// requireSameAccount is ErrRevisionChanged when the account's authorization is no longer the one
// basis holds, so an answer about other credentials is not saved.
func (m *Module) requireSameAccount(ctx context.Context, s *scoped.Scoped, basis *connections.OpenedAccount) error {
	if basis == nil {
		return nil
	}
	now, err := m.connections.Authorize(ctx, s, basis.ID)
	if err != nil {
		return err
	}
	if now.Version != basis.Version || !maps.Equal(now.Authorization, basis.Authorization) {
		return ErrRevisionChanged
	}
	return nil
}

// saveEdit writes an Update to the Integration row: apply sets what it changes and promote makes it
// its Channel's default. A promotion and a new config move Live use, so it takes the Workspace's
// lock (ADR 0108). A promotion clears the channel's current default first, in the same transaction.
// The write is made on revision (ADR 0119), and its miss is told at the write: a Delete that landed
// meanwhile leaves no row to edit (ErrNotFound), and a write since the edit was read is
// ErrRevisionChanged; a nil revision names none, and the last write wins (ADR 0205).
func (m *Module) saveEdit(ctx context.Context, wl *scoped.WorkspaceLocked, row *ent.Integration, revision *int64, promote bool, apply func(*scoped.IntegrationScopedUpdateOne)) (*ent.Integration, error) {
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
	if err != nil {
		return nil, err
	}
	return updated, m.checkFrom(ctx, wl, row, updated)
}

// withStateByID reads the Integration id of the scope, deleted or not, with its provider state (ADR
// 0168).
func withStateByID(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Integration, error) {
	return s.Integration().QueryWithDiscarded().Where(integration.ID(id)).WithProviderState().
		WithConnection(func(q *ent.ConnectionQuery) { q.WithProviderState() }).Only(ctx)
}

// withState is the query of the scope's kept Integrations, each with its provider state (ADR 0168)
// and the Connection it sends through with its own (ADR 0327).
func withState(s *scoped.Scoped) *ent.IntegrationQuery {
	return s.Integration().Query().WithProviderState().WithConnection(func(q *ent.ConnectionQuery) { q.WithProviderState() })
}

// reportRate stores a Provider's own send rate on the Connection the sender sends through, as the
// per-second side of what the provider reports (ADR 0023, ADR 0327): a provider just connected
// again is held to its own rate. It stores nothing for a sender with no Connection or a provider
// that names no rate this way.
func (m *Module) reportRate(ctx context.Context, s *scoped.Scoped, connectionID *int64, perSecond *int) error {
	if connectionID == nil || perSecond == nil {
		return nil
	}
	return m.connections.SetReportedRate(ctx, s, *connectionID, *perSecond)
}

// refuseDiscarded is ErrNotFound for a deleted Integration, which is discarded and kept (ADR 0049).
func refuseDiscarded(row *ent.Integration) error {
	if row.DiscardedAt != nil {
		return ErrNotFound
	}
	return nil
}

// sealEditedConfig validates an edited provider config and seals it, nil when the edit sends
// none.
func (m *Module) sealEditedConfig(ctx context.Context, scope *scoped.Scoped, row *ent.Integration, cfg *ConfigInput) (*string, error) {
	if cfg == nil {
		return nil, nil
	}
	edited := *cfg
	if cfg.Generic != nil {
		generic, err := m.keepSecrets(ctx, row, *cfg.Generic)
		if err != nil {
			return nil, err
		}
		edited.Generic = &generic
	}
	_, plaintext, err := m.marshal(ctx, scope, edited)
	if err != nil {
		return nil, err
	}
	if err := m.refuseGenericChange(row, *cfg.Generic); err != nil {
		return nil, err
	}
	if plaintext, err = m.keepUnknown(ctx, row, *cfg.Generic, plaintext); err != nil {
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
func applyEdit(upd *scoped.IntegrationScopedUpdateOne, in UpdateInput, name, sealed *string, inb inboundSide) {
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
	in.IsDefault.ApplySet(upd.SetIsDefault)
}

// refuse is the refusal of the request field named field, worded by key with args.
func refuse(field string, key i18n.ID, args map[string]any) error {
	return validation.RefuseField(field, "integrations: "+key.Key(), key).Args(args)
}

// discoverQuota queues the send quota lookup (ADR 0023) of the Connection a saved Integration sends
// through on q, the transaction of the save, when its provider can report one (SES), so the lookup
// is queued iff the save commits. Providers without a quota, and senders with no Connection, are
// skipped.
func (m *Module) discoverQuota(ctx context.Context, s *scoped.Scoped, row *ent.Integration) error {
	if row.ConnectionID == nil || !m.reportsQuota(ctx, row) {
		return nil
	}
	return m.bus.EnqueueIn(ctx, s, RefreshQuotaArgs{WorkspaceID: row.WorkspaceID, ConnectionID: *row.ConnectionID}, nil)
}

// discoverAccountQuota is discoverQuota for a Connection whose credentials were just saved, which
// has the readings of the old ones cleared (ADR 0327).
func (m *Module) discoverAccountQuota(ctx context.Context, s *scoped.Scoped, row *ent.Connection) error {
	if !slices.Contains(m.providerCatalog.PeriodicQuotaProviders(ctx), row.ProviderID) {
		return nil
	}
	return m.bus.EnqueueIn(ctx, s, RefreshQuotaArgs{WorkspaceID: row.WorkspaceID, ConnectionID: row.ID}, nil)
}

// reportsQuota reports whether the Integration's provider can say what it allows: whether its
// sender is a messaging.QuotaReader.
func (m *Module) reportsQuota(ctx context.Context, row *ent.Integration) bool {
	ok, err := reportsQuota(ctx, m.cipher, m.providerCatalog, row)
	return err == nil && ok
}

// clearDefault unsets the channel's default Integration unless it is promoted, the one about to be
// made default (0 for a new one), under the Workspace's lock the promotion needs (ADR 0108).
func clearDefault(ctx context.Context, l *scoped.WorkspaceLocked, channel channels.Channel, promoted int64) error {
	_, err := l.Integration().Update().
		Where(integration.ChannelEQ(channel), integration.IsDefault(true), integration.IDNEQ(promoted)).
		SetIsDefault(false).
		Save(ctx)
	return err
}

// marshal validates the sender's config, derives its Channel, and returns the cleartext JSON to
// seal, its text trimmed.
func (m *Module) marshal(ctx context.Context, s *scoped.Scoped, in ConfigInput) (channels.Channel, []byte, error) {
	if in.Generic == nil {
		return "", nil, configError(i18n.Msg(i18n.ErrorsIntegrationProviderUnsupported, nil))
	}
	return m.marshalGeneric(ctx, s, *in.Generic)
}

// defaultName is what an Integration created without a name is called: after where it sends from.
func defaultName(c RedactedConfig) string {
	return cmp.Or(c.Generic.Address, c.Generic.DisplayName, string(c.Generic.ProviderID))
}

// prepareDefault chooses the Channel's first Integration or a requested default, and clears any
// previous default in the same locked transaction. A Built-in provider's sender is the default only
// when asked (ADR 0058, ADR 0319).
func prepareDefault(ctx context.Context, wl *scoped.WorkspaceLocked, builtIn bool, channel channels.Channel, asked bool) (bool, error) {
	if !asked && !builtIn {
		// A Built-in provider's sender is not the default by itself, so it does not keep the first
		// real sender of the Channel from being one (ADR 0319).
		kept, err := wl.Integration().Query().Where(integration.ChannelEQ(channel), integration.ConnectionIDNotNil()).Exist(ctx)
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

// configError is a provider config the catalog refuses, worded by why it does.
func configError(why i18n.Text) error {
	return refuse(fieldname.Config, i18n.ErrorsIntegrationConfigInvalid, map[string]any{detailKey: why})
}

// RedactedConfig is the read-side provider config: no password, no secret key.
type RedactedConfig struct {
	Generic *RedactedGeneric
}

// Redact opens the stored config and returns it without secrets.
func (m *Module) Redact(row *ent.Integration) (RedactedConfig, error) {
	return redact(m.cipher, row)
}

func redact(cipher *secrets.Cipher, row *ent.Integration) (RedactedConfig, error) {
	plaintext, err := cipher.Decrypt(row.ConfigEncrypted)
	if err != nil {
		return RedactedConfig{}, err
	}
	cfg, err := redactGeneric(plaintext)
	if cfg.Generic != nil {
		cfg.Generic.ConnectionID = row.ConnectionID
	}
	return cfg, err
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
	case in.Generic != nil:
		return in.Generic.ConnectionID
	}
	return nil
}

// connectNewSender asks the Provider to point itself at a new sender, before the save: account is the
// one the save inserts, nil for a sender of a saved Connection. It answers the settings to store and
// what takes the registration back.
func (m *Module) connectNewSender(ctx context.Context, s *scoped.Scoped, h *hooked, config ConfigInput, c connection, account *connections.PreparedAccount) (plaintext []byte, hook *hookRegistration, err error) {
	byNumber := config.Generic != nil && config.Generic.Channel.KeepsCallbackSetup()
	if (h == nil && !byNumber) || (h != nil && !c.enabled) || (account == nil && c.connectionID == nil) {
		return c.plaintext, nil, nil
	}
	// Without a hook of its own the sender is a phone number (byNumber).
	if h == nil {
		switch config.Generic.Channel {
		case channels.WhatsApp:
			// A WhatsApp sender's Provider is asked once the sender is saved (setWhatsAppCallbacks).
			plaintext, err = m.prepareWhatsAppSender(ctx, s, whatsAppSender{plaintext: c.plaintext})
			return plaintext, nil, err
		case channels.SMS:
		case channels.Email, channels.Telegram:
			// Neither keeps a Callback setup.
		}
	}
	var opened connections.OpenedAccount
	if account != nil {
		opened, err = m.connections.AuthorizePrepared(ctx, s, account)
	} else {
		opened, err = m.connections.Authorize(ctx, s, *c.connectionID)
	}
	if err != nil {
		return nil, nil, err
	}
	if h != nil {
		hook, err = h.connect(ctx, m, s, opened, c)
		return c.plaintext, hook, err
	}
	return m.prepareSMSSender(ctx, s, 0, opened, c.plaintext, *c.key)
}

// askToSetCallbacks prepares the phone number an edit writes the config of: an SMS number's
// callbacks are set now, a WhatsApp number's once it is saved (setWhatsAppCallbacks).
func (m *Module) askToSetCallbacks(ctx context.Context, s *scoped.Scoped, row *ent.Integration, cfg *ConfigInput, asked askedEdit) (askedEdit, error) {
	connectionID := senderConnection(cfg)
	if connectionID == nil || cfg.Generic == nil || !cfg.Generic.Channel.KeepsCallbackSetup() || asked.sealed == nil {
		return asked, nil
	}
	plaintext, err := m.cipher.Decrypt(*asked.sealed)
	if err != nil {
		return askedEdit{}, err
	}
	var hook *hookRegistration
	switch cfg.Generic.Channel {
	case channels.SMS:
		var account connections.OpenedAccount
		if account, err = m.connections.Authorize(ctx, s, *connectionID); err == nil {
			plaintext, hook, err = m.prepareSMSSender(ctx, s, row.ID, account, plaintext, row.IngestKey)
		}
	case channels.WhatsApp:
		var saved messaging.GenericSenderConfig
		if saved, err = storedGeneric(m.cipher, row); err == nil {
			plaintext, err = m.prepareWhatsAppSender(ctx, s, whatsAppSender{id: row.ID, plaintext: plaintext, verifyToken: saved.VerifyToken})
		}
	case channels.Email, channels.Telegram:
		// Neither keeps a Callback setup.
	}
	if err != nil {
		return askedEdit{}, err
	}
	sealed, err := m.cipher.Encrypt(plaintext)
	if err != nil {
		m.undoHook(ctx, s, row.ID, hook)
		return askedEdit{}, err
	}
	asked.sealed, asked.claims, asked.hook = &sealed, true, hook
	return asked, nil
}

func (m *Module) editSender(ctx context.Context, scope *scoped.Scoped, row *ent.Integration, cfg *ConfigInput, asked askedEdit) (*int64, error) {
	if err := m.refuseMovedSender(ctx, scope, row, cfg); err != nil {
		return nil, err
	}
	// A business phone number has no Callback setup to claim it before the save, so its edit claims it
	// whenever it writes the config (ADR 0292).
	claims := asked.claims
	switch row.Channel {
	case channels.WhatsApp:
		claims = true
	case channels.Email, channels.SMS, channels.Telegram:
	}
	if asked.sealed != nil && claims {
		plaintext, err := m.cipher.Decrypt(*asked.sealed)
		if err != nil {
			return nil, err
		}
		if err := m.claimSender(ctx, scope, row.ID, plaintext); err != nil {
			return nil, err
		}
	}

	return senderConnection(cfg), nil
}

func saveNewSender(ctx context.Context, ts *scoped.Scoped, create *scoped.IntegrationScopedCreate) (*ent.Integration, error) {
	var row *ent.Integration
	if err := constraints.Write(ctx, ts, func() (err error) {
		row, err = create.Save(ctx)
		return err
	}); err != nil {
		return nil, err
	}
	// The time of its last Delivery notice lives beside it (ADR 0168).
	state, err := ts.IntegrationProviderState().Create().
		SetIntegrationID(row.ID).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	row.Edges.ProviderState = state

	return row, nil
}

// refuseSenderOn refuses a sender on an account that takes none, by the rule the read of the
// Connection answers by: one that is created, or moved there (except is its id, 0 for a new one). A
// sender of a Built-in provider has no account. That the Provider is available is SenderUse's
// refusal, which comes first.
func (m *Module) refuseSenderOn(ctx context.Context, s *scoped.Scoped, use providercatalog.SenderUse, connectionID *int64, except int64) error {
	if connectionID == nil {
		return nil
	}
	row, err := m.connections.Get(ctx, s, *connectionID)
	if err != nil {
		return err
	}
	taken, err := hasSender(ctx, s, *connectionID, except)
	if err != nil {
		return err
	}
	switch newsender.Of(newsender.Account{
		ProviderAvailable: true,
		Paused:            row.Paused,
		OneSender:         use.Setup.SendersPerAccount == providercatalog.SendersOne,
		HasSender:         taken,
	}) {
	case newsender.Paused:
		return errAccountPaused
	case newsender.HasSender:
		return accountHasSender(use)
	// SenderUse has refused a Provider that is not available.
	case newsender.None, newsender.ProviderUnavailable:
	}
	return nil
}

// refuseMovedSender is refuseSenderOn for an edit of row whose config names another account. One
// that leaves the sender on its account is not refused, also when that account is paused.
func (m *Module) refuseMovedSender(ctx context.Context, s *scoped.Scoped, row *ent.Integration, cfg *ConfigInput) error {
	connectionID := senderConnection(cfg)
	if !movesTo(row, connectionID) {
		return nil
	}
	use, err := m.providerCatalog.SenderUse(ctx, cfg.Generic.ProviderID, row.Channel)
	if err != nil {
		return err
	}
	return m.refuseSenderOn(ctx, s, use, connectionID, row.ID)
}

// movesTo reports whether naming connectionID, nil for none, moves row to another account.
func movesTo(row *ent.Integration, connectionID *int64) bool {
	return connectionID != nil && (row.ConnectionID == nil || *row.ConnectionID != *connectionID)
}

// hasSender reports whether the account has a sender other than except.
func hasSender(ctx context.Context, s *scoped.Scoped, connectionID, except int64) (bool, error) {
	return s.Integration().Query().Where(integration.ConnectionIDEQ(connectionID), integration.IDNEQ(except)).Exist(ctx)
}

func accountHasSender(use providercatalog.SenderUse) error {
	return refuse(validation.Nested(fieldname.Config, fieldname.ConnectionID), i18n.ErrorsIntegrationAccountHasSender, map[string]any{providerKey: use.DisplayName})
}

// ErrFromNotVerified names the address a promotion or edit would put into use.
var ErrFromNotVerified = validation.RefuseField(fieldname.Config, "integrations: from email must be on a verified sending domain", i18n.ErrorsIntegrationFromNotVerified)

// checkFrom checks the saved config while the write can still roll back. Only a
// promotion or a changed address moves use. A Test inbox needs no Sending domain.
func (m *Module) checkFrom(ctx context.Context, l *scoped.WorkspaceLocked, before, after *ent.Integration) error {
	switch after.Channel {
	case channels.SMS, channels.Telegram, channels.WhatsApp:
		return nil
	case channels.Email:
	}
	if after.ConnectionID == nil {
		return nil
	}
	promoted := after.IsDefault && !before.IsDefault
	if !promoted && before.ConfigEncrypted == after.ConfigEncrypted {
		return nil
	}
	next, err := storedGeneric(m.cipher, after)
	if err != nil {
		return err
	}
	if !promoted {
		previous, err := storedGeneric(m.cipher, before)
		if err != nil {
			return err
		}
		if previous.Address == next.Address {
			return nil
		}
	}
	return requireFrom(ctx, l, next.Address, after.Name)
}

func requireFrom(ctx context.Context, l *scoped.WorkspaceLocked, address, name string) error {
	from, err := emailaddress.Parse(address)
	if err != nil {
		return err
	}
	err = domaincheck.New().RequireFrom(ctx, l, from, name)
	if unverified, ok := errors.AsType[*domaincheck.UnverifiedFromError](err); ok {
		return ErrFromNotVerified.With(i18n.Raw(unverified.Address))
	}
	return err
}
