// Package connections owns Workspace authorizations for Provider accounts.
package connections

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strconv"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/connectionsyncrun"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/connectionbounds"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/workspacebounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

var (
	ErrNotFound            = validation.NotFound("connections: connection not found", i18n.ErrorsConnectionNotFound)
	errSettingsChanged     = validation.Conflict("connections: settings changed", i18n.ErrorsConnectionSettingsChanged)
	errSettingsUnusable    = validation.Conflict("connections: settings unusable", i18n.ErrorsConnectionSettingsUnusable)
	errDifferentAccount    = validation.Conflict("connections: replacement account differs", i18n.ErrorsConnectionDifferentAccount)
	errReplacementRejected = validation.Conflict("connections: replacement authorization rejected", i18n.ErrorsConnectionReplacementRejected)
	// errAuthorizationRejected is the refusal of credentials the Provider's check rejected when they
	// were to be saved (ADR 0299).
	errAuthorizationRejected   = validation.RefuseField(fieldname.Authorization, "connections: authorization rejected by the provider", i18n.ErrorsConnectionAuthorizationRejected)
	errVerificationUnavailable = validation.Unavailable("connections: authorization verification unavailable", i18n.ErrorsConnectionVerificationUnavailable)
	errManagedAction           = validation.Denied("connections: managed action restricted", i18n.ErrorsConnectionManagedAction)
	errInUse                   = validation.Conflict("connections: connection in use", i18n.ErrorsConnectionInUse)
)

type Module struct {
	appURL   origin.Origin
	cipher   *secrets.Cipher
	catalog  *providercatalog.Module
	bus      *events.Bus
	now      func() time.Time
	executor providerexec.Executor

	people    *contacts.Intake
	recording *eventrecording.Module
	stops     *channelstop.Module
}

// Deps is what the module is built over. People, Recording and Stops apply the records of an Import
// stream.
type Deps struct {
	Cipher    *secrets.Cipher
	Catalog   *providercatalog.Module
	Bus       *events.Bus
	Now       func() time.Time
	AppURL    origin.Origin
	Executor  providerexec.Executor
	People    *contacts.Intake
	Recording *eventrecording.Module
	Stops     *channelstop.Module
}

func New(deps Deps) *Module {
	return &Module{
		appURL: deps.AppURL, cipher: deps.Cipher, catalog: deps.Catalog, bus: deps.Bus, now: deps.Now, executor: deps.Executor,
		people: deps.People, recording: deps.Recording, stops: deps.Stops,
	}
}

type CreateInput struct {
	Name          string
	ProviderID    providers.ID
	Authorization map[string]string
}

func (m *Module) Create(ctx context.Context, s *ent.Scoped, input CreateInput) (*ent.Connection, error) {
	prepared, err := m.prepareCreate(ctx, input)
	if err != nil {
		return nil, err
	}
	// An account that is its Provider's only sender holds its identity across the Instance: the check
	// and the write take the one lock of that identity, so two Workspaces cannot both pass it.
	var row *ent.Connection
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		if prepared.identity != "" {
			if err := m.bus.LockIn(ctx, ts, identityKey(prepared.provider, prepared.identity)); err != nil {
				return err
			}
			if err := m.refuseClaimed(ctx, ts, prepared.setup, input.Authorization, 0); err != nil {
				return err
			}
		}
		var err error
		row, err = saveAccount(ctx, ts, prepared)
		return err
	})
	return m.withStandingOrError(ctx, s, row, err)
}

type preparedCreate struct {
	name, sealed    string
	providerAccount string
	provider        providers.ID
	settingsVersion int32
	setup           providercatalog.Setup
	check           CheckReport
	// identity is what names the account across the Instance when its Provider takes one sender per
	// account: blank for any other.
	identity string
}

// exclusive reports whether the Provider's account holds an identity no other account has: it takes
// one sender, so the account is the sender, and its schema names the fields that identify it.
func exclusive(setup providercatalog.Setup) bool {
	return setup.SendersPerAccount == providercatalog.SendersOne && setup.Account != nil && len(setup.Account.Identity) > 0
}

func identityKey(provider providers.ID, identity string) int64 {
	// Workspace 0 gives the lock an Instance-wide namespace.
	return postgres.DestinationKey("provider-account", 0, string(provider), identity)
}

func (m *Module) prepareCreate(ctx context.Context, input CreateInput) (preparedCreate, error) {
	provider, authorization := input.ProviderID, input.Authorization
	name, err := validation.Name(input.Name)
	if err != nil {
		return preparedCreate{}, err
	}
	setup, err := m.catalog.AccountSetup(ctx, provider)
	if err != nil {
		return preparedCreate{}, err
	}
	sealed, err := m.sealSettings(setup, authorization)
	if err != nil {
		return preparedCreate{}, err
	}
	// Outside any transaction: the Provider is asked before the account is written.
	report, err := m.checkNewAuthorization(ctx, setup, authorization)
	if err != nil {
		return preparedCreate{}, err
	}
	prepared := preparedCreate{name: name, provider: provider, sealed: sealed, settingsVersion: narrow.Int32(int64(setup.Version)), setup: setup, check: report.CheckReport, providerAccount: report.accountID}
	if exclusive(setup) {
		prepared.identity = setup.Account.IdentityValue(authorization)
	}
	return prepared, nil
}

// saveAccount makes the Connection and its provider state, on the transaction s.
func saveAccount(ctx context.Context, s *ent.Scoped, p preparedCreate) (*ent.Connection, error) {
	row, err := s.Connection().Create().
		SetName(p.name).SetProviderID(p.provider).
		SetManaged(false).SetCanChangeAuthorization(!p.setup.AccountFree).SetCanSetPause(true).SetCanDelete(true).
		SetProviderAccountID(p.providerAccount).SetSettingsVersion(p.settingsVersion).SetAuthorizationEncrypted(p.sealed).Save(ctx)
	if err != nil {
		return nil, err
	}
	return row, createState(ctx, s, row.ID)
}

func (m *Module) sealSettings(setup providercatalog.Setup, authorization map[string]string) (string, error) {
	if err := setup.ValidateAccount(authorization); err != nil {
		return "", err
	}
	if setup.AccountFree {
		return "", nil
	}
	return secrets.SealJSON(m.cipher, authorization)
}

// sealEdited seals the authorization an edit saves. The changes the Member submits are validated
// whole, and the values carried over from the saved one by the fields this release names.
func (m *Module) sealEdited(setup providercatalog.Setup, authorization, changes map[string]string) (string, error) {
	if setup.AccountFree {
		return m.sealSettings(setup, authorization)
	}
	checked := setup.Account.Known(authorization)
	maps.Copy(checked, changes)
	if err := setup.ValidateAccount(checked); err != nil {
		return "", err
	}
	return secrets.SealJSON(m.cipher, authorization)
}

// All reads the Connections of the Workspace in name order.
func (m *Module) All(ctx context.Context, s *ent.Scoped) ([]*ent.Connection, error) {
	rows, err := s.Connection().Query().Order(ent.Asc(connection.FieldName), ent.Asc(connection.FieldID)).
		Select(metadataFields...).All(ctx)
	if err != nil {
		return nil, err
	}
	return rows, m.WithStanding(ctx, s, rows...)
}

// List reads one page of Connection metadata ascending by id, with the exact totals (ADR 0342). Like All it selects the metadata only, which pagination.List cannot do.
func (m *Module) List(ctx context.Context, s *ent.Scoped, p pagination.Params) (pagination.Page[*ent.Connection], error) {
	total, err := s.Connection().Query().Count(ctx)
	if err != nil {
		return pagination.Page[*ent.Connection]{}, err
	}
	rows, err := s.Connection().Query().Order(ent.Asc(connection.FieldID)).
		Limit(p.PageSize).Offset(p.Offset()).Select(metadataFields...).All(ctx)
	if err != nil {
		return pagination.Page[*ent.Connection]{}, err
	}
	page := pagination.NewPage(rows, p, total)
	return page, m.WithStanding(ctx, s, page.Items...)
}

func (m *Module) Get(ctx context.Context, s *ent.Scoped, id int64) (*ent.Connection, error) {
	row, err := readConnection(ctx, s, id, metadataFields)
	return m.withStandingOrError(ctx, s, row, err)
}

var oauthMetadataFields = append(slices.Clone(metadataFields),
	connection.FieldExternalAccount, connection.FieldAuthorizationEncrypted)

// Details holds a Connection and the safe metadata for its OAuth grant.
type Details struct {
	Connection    *ent.Connection
	OAuthMetadata *OAuthMetadata
	// WaitingOrderEvents is how many store deliveries a paused Connection keeps for its resume.
	WaitingOrderEvents int64
	// NeedsAttention is set by the use case that reads the account's senders (senderattention): the
	// account holds none of what says so.
	NeedsAttention bool
}

// GetWithOAuthMetadata reads the Connection and the last recorded grant from the same row.
func (m *Module) GetWithOAuthMetadata(ctx context.Context, s *ent.Scoped, id int64) (Details, error) {
	row, err := readConnection(ctx, s, id, oauthMetadataFields)
	if err != nil {
		return Details{}, err
	}
	if err := m.WithStanding(ctx, s, row); err != nil {
		return Details{}, err
	}
	metadata, err := m.oauthMetadata(row)
	// Keep the sealed authorization inside the Connections module.
	row.AuthorizationEncrypted = ""
	if err != nil {
		return Details{}, err
	}
	var waiting int
	if row.Paused {
		if waiting, err = waitingOrderEvents(ctx, s, id); err != nil {
			return Details{}, err
		}
	}
	return Details{Connection: row, OAuthMetadata: metadata, WaitingOrderEvents: int64(waiting)}, nil
}

func readConnection(ctx context.Context, s *ent.Scoped, id int64, fields []string) (*ent.Connection, error) {
	row, err := s.Connection().Query().Where(connection.ID(id)).Select(fields...).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return row, err
}

// readAccount reads a Connection that matches where with its sealed settings. With active set, a
// paused one is ErrNotFound.
func readAccount(ctx context.Context, s *ent.Scoped, id int64, active bool, where ...predicate.Connection) (*ent.Connection, error) {
	query := s.Connection().Query().Where(connection.ID(id)).Where(where...)
	if active {
		query.Where(connection.Paused(false))
	}
	row, err := query.Select(connection.FieldProviderID, connection.FieldSettingsVersion, connection.FieldAuthorizationEncrypted,
		connection.FieldCanChangeAuthorization, connection.FieldProviderAccountID).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return row, err
}

// UpdateInput is an edit of a Connection: its name, a new authorization and its Provider limit
// (ADR 0327). A Provider limit that keeps leaves the stored one and clears to no limit.
type UpdateInput struct {
	Name          string
	Authorization map[string]string
	MaxPerSecond  patch.Field[int]
	MaxPerDay     patch.Field[int]
}

// PreparedUpdate is an edit of a Connection the Provider has answered for, ready to save.
type PreparedUpdate struct {
	id           int64
	name         string
	maxPerSecond patch.Field[int]
	maxPerDay    patch.Field[int]
	// previous is the sealed authorization the edit was checked against and sealed its replacement,
	// both blank when the edit keeps the authorization.
	previous, sealed string
	// version is the settings version of sealed.
	version int32
	senders []senderRewrite
}

// RewriteSenders stores, through save on the transaction s, the senders' settings that a new
// authorization brought to the version it was made in.
func (m *Module) RewriteSenders(ctx context.Context, s *ent.Scoped, p *PreparedUpdate, save SaveSenderSettings) error {
	for _, sender := range p.senders {
		if err := save(ctx, s, sender.row, sender.sealed); err != nil {
			return err
		}
	}
	return nil
}

// ReplacesAuthorization reports whether the edit stores a new authorization.
func (p *PreparedUpdate) ReplacesAuthorization() bool { return p.sealed != "" }

// PrepareUpdate checks an edit and asks the Provider about a new authorization, outside any
// transaction. The caller saves it with ApplyUpdate and renews the senders of the account
// (integrations.Module.UpdateConnection).
func (m *Module) PrepareUpdate(ctx context.Context, s *ent.Scoped, id int64, input UpdateInput) (*PreparedUpdate, error) {
	name, err := validation.Name(input.Name)
	if err != nil {
		return nil, err
	}
	if err := checkProviderLimit(input.MaxPerSecond.Ptr(), input.MaxPerDay.Ptr()); err != nil {
		return nil, err
	}
	changes := maps.Clone(input.Authorization)
	maps.DeleteFunc(changes, func(_ string, value string) bool { return value == "" })
	if len(changes) == 0 {
		return &PreparedUpdate{id: id, name: name, maxPerSecond: input.MaxPerSecond, maxPerDay: input.MaxPerDay}, nil
	}
	current, err := readAccount(ctx, s, id, false)
	if err != nil {
		return nil, err
	}
	if !current.CanChangeAuthorization {
		return nil, errManagedAction
	}
	setup, err := m.catalog.AccountSetup(ctx, current.ProviderID)
	if err != nil {
		return nil, err
	}
	state, err := readState(ctx, s, id)
	if err != nil {
		return nil, err
	}
	from := narrow.Uint32(int64(current.SettingsVersion))
	previous, err := secrets.OpenJSON[map[string]string](m.cipher, current.AuthorizationEncrypted)
	// A Connection whose settings cannot be used (ADR 0349), stopped for them or not yet judged, takes
	// a new authorization in place of one that may not open or be of another version.
	unusable := state.SettingsStoppedAt != nil || err != nil || !setup.Reads(from)
	outdated := setup.Version != from
	authorization, previous, err := m.mergedAuthorization(ctx, setup, authorizationEdit{from: from, unusable: unusable, previous: previous, changes: changes})
	if err != nil {
		return nil, err
	}
	if current.ProviderAccountID == "" {
		// Without an identity to compare, only an account the app can no longer use is replaced.
		if len(setup.Account.Identity) == 0 && !unusable {
			return nil, errVerificationUnavailable
		}
		if !setup.Account.SameIdentity(previous, authorization) {
			return nil, errDifferentAccount
		}
	}
	sealed, err := m.sealEdited(setup, authorization, changes)
	if err != nil {
		return nil, err
	}
	report, err := m.checkNewAuthorization(ctx, setup, authorization)
	if err != nil {
		if errors.Is(err, errAuthorizationRejected) {
			if failure := m.recordSetupFailure(ctx, s, id, "rotateAuthorization", integrationv1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS); failure != nil {
				return nil, failure
			}
		}
		return nil, err
	}
	if current.ProviderAccountID != "" && report.accountID != current.ProviderAccountID {
		return nil, errDifferentAccount
	}

	prepared := &PreparedUpdate{id: id, name: name, maxPerSecond: input.MaxPerSecond, maxPerDay: input.MaxPerDay, previous: current.AuthorizationEncrypted, sealed: sealed, version: narrow.Int32(int64(setup.Version))}
	if outdated {
		if prepared.senders, err = m.translateSenders(ctx, s, setup, id, from); err != nil {
			return nil, err
		}
	}
	return prepared, nil
}

// authorizationEdit is a new authorization beside the one saved, which is of version from.
type authorizationEdit struct {
	from              uint32
	unusable          bool
	previous, changes map[string]string
}

// mergedAuthorization is what an edit saves: the changes over the saved values, and those values in
// the version the edit is made in.
func (m *Module) mergedAuthorization(ctx context.Context, setup providercatalog.Setup, edit authorizationEdit) (merged, previous map[string]string, err error) {
	previous = edit.previous
	outdated := edit.from != setup.Version
	// The edit is saved in the written version, so the values the Member does not change are
	// translated to it.
	if outdated && !edit.unusable {
		if previous, err = m.translateAccount(ctx, setup, edit.from, previous); err != nil {
			return nil, nil, err
		}
	}
	merged = map[string]string{}
	if !outdated || !edit.unusable {
		maps.Copy(merged, previous)
	}
	maps.Copy(merged, edit.changes)
	return merged, previous, nil
}

// translateAccount is the settings of an account of version from in the version the setup writes.
func (m *Module) translateAccount(ctx context.Context, setup providercatalog.Setup, from uint32, settings map[string]string) (map[string]string, error) {
	manifest, err := m.manifestOf(ctx, setup.ProviderID)
	if err != nil {
		return nil, err
	}
	if manifest == nil {
		return nil, errVerificationUnavailable
	}
	check := m.candidate(manifest, setup)
	translated, fault, issue := check.translate(ctx, from, integrationv1.Capability_CAPABILITY_UNSPECIFIED, settings)
	switch {
	case issue != "":
		return nil, errVerificationUnavailable
	case fault != "":
		return nil, errSettingsUnusable
	}
	return translated, nil
}

// translateSenders brings the senders of the account id from the version from to the one a new
// authorization is made in, so that none has to be set up again. One the adapter cannot translate
// stays as it is, labelled with its own version: nothing is sent through it until its Member saves it
// again.
func (m *Module) translateSenders(ctx context.Context, s *ent.Scoped, setup providercatalog.Setup, id int64, from uint32) ([]senderRewrite, error) {
	rows, err := senders(s, id).Order(ent.Asc(integration.FieldID)).Select(senderFields...).All(ctx)
	if err != nil {
		return nil, err
	}
	manifest, err := m.manifestOf(ctx, setup.ProviderID)
	if err != nil {
		return nil, err
	}
	if manifest == nil {
		return nil, errVerificationUnavailable
	}
	check := m.candidate(manifest, setup)
	check.adopt = true
	var rewrites []senderRewrite
	for _, row := range rows {
		sealed, _, _, issue := check.use(ctx, from, row)
		if issue != "" {
			return nil, errVerificationUnavailable
		}
		if sealed != "" {
			rewrites = append(rewrites, senderRewrite{row: row, sealed: sealed})
		}
	}
	return rewrites, nil
}

// ApplyUpdate saves a prepared edit on the transaction s. A new authorization replaces only the one
// it was checked against.
func (m *Module) ApplyUpdate(ctx context.Context, s *ent.Scoped, p *PreparedUpdate) (*ent.Connection, error) {
	update := s.Connection().UpdateOneID(p.id).Where(connection.DiscardedAtIsNil()).SetName(p.name)
	p.maxPerSecond.Apply(update.SetMaxPerSecond, update.ClearMaxPerSecond)
	p.maxPerDay.Apply(update.SetMaxPerDay, update.ClearMaxPerDay)
	if !p.ReplacesAuthorization() {
		row, err := update.Save(ctx)
		if ent.IsNotFound(err) {
			return nil, ErrNotFound
		}
		return row, err
	}
	row, err := update.Where(connection.AuthorizationEncryptedEQ(p.previous)).SetAuthorizationEncrypted(p.sealed).SetSettingsVersion(p.version).Save(ctx)
	if ent.IsNotFound(err) {
		return nil, errSettingsChanged
	}
	if err != nil {
		return nil, err
	}
	// The account may be another one's: what the provider said of the old credentials goes with them.
	if err := m.RenewCredentials(ctx, s, row.ID); err != nil {
		return nil, err
	}
	return row, m.bus.RecordAuditIn(ctx, s, &events.AuditEntry{
		WorkspaceID: s.WorkspaceID(), Actor: s.Actor(),
		Action:     events.ActionConnectionAuthorizationUpdate,
		TargetType: connection.Label, TargetID: strconv.FormatInt(row.ID, 10), TargetName: row.Name,
		Diff: map[string]any{"authorization": "changed"},
	})
}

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
			connectionbounds.MaxPerSecondMin, connectionbounds.MaxPerSecondMax))
	}
	if perDay != nil {
		refusals = append(refusals, validation.Range(fieldname.MaxPerDay, *perDay,
			workspacebounds.MaxPerDayMin, workspacebounds.MaxPerDayMax))
	}
	return limitLabels.Fields(refusals...)
}

var metadataFields = []string{
	connection.FieldID, connection.FieldName, connection.FieldProviderID, connection.FieldSettingsVersion,
	connection.FieldPaused, connection.FieldManaged, connection.FieldCanChangeAuthorization,
	connection.FieldCanSetPause, connection.FieldCanDelete,
	connection.FieldMaxPerSecond, connection.FieldMaxPerDay,
	connection.FieldCreatedAt,
}

func (m *Module) SetPaused(ctx context.Context, s *ent.Scoped, id int64, paused bool) (*ent.Connection, error) {
	row, err := m.setPaused(ctx, s, id, paused)
	return m.withStandingOrError(ctx, s, row, err)
}

func (m *Module) setPaused(ctx context.Context, s *ent.Scoped, id int64, paused bool) (*ent.Connection, error) {
	var row *ent.Connection
	err := m.bus.WithinWorkspaceLockEnqueueTx(ctx, s, func(l *ent.WorkspaceLocked, pub events.Publisher, q events.Enqueuer) error {
		current, err := m.Get(ctx, l.Scope(), id)
		if err != nil {
			return err
		}
		if !current.CanSetPause {
			return errManagedAction
		}
		if current.Paused == paused {
			row = current
			return nil
		}
		row, err = l.Scope().Connection().UpdateOneID(id).Where(connection.DiscardedAtIsNil()).SetPaused(paused).Save(ctx)
		if err != nil {
			return err
		}
		if !paused {
			if err := queueWaitingOrderEvents(ctx, l.Scope(), q, id); err != nil {
				return err
			}
		}
		return recordConnectionActivity(ctx, l.Scope(), pub, id, events.ActionConnectionConfigure,
			map[string]any{connection.FieldPaused: events.Change(current.Paused, paused)})
	})
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return row, err
}

type DeleteBlocker string

const (
	DeleteBlockerManaged            DeleteBlocker = "managed"
	DeleteBlockerTopicSubscriptions DeleteBlocker = "topicSubscriptions"
	DeleteBlockerSenders            DeleteBlocker = "senders"
)

type Dependencies struct {
	Senders            []*ent.Integration
	TopicSubscriptions bool
	DeleteBlockedBy    DeleteBlocker
}

func (m *Module) Dependencies(ctx context.Context, s *ent.Scoped, id int64) (Dependencies, error) {
	current, err := m.Get(ctx, s, id)
	if err != nil {
		return Dependencies{}, err
	}
	rows, err := senders(s, id).Order(ent.Asc(integration.FieldName), ent.Asc(integration.FieldID)).
		Select(integration.FieldID, integration.FieldName).All(ctx)
	if err != nil {
		return Dependencies{}, err
	}
	subscribed, err := topicSubscriptionsInUse(ctx, s, id)
	if err != nil {
		return Dependencies{}, err
	}
	return Dependencies{
		Senders:            rows,
		TopicSubscriptions: subscribed,
		DeleteBlockedBy:    deleteBlocker(current, subscribed, len(rows) > 0),
	}, nil
}

func (m *Module) Delete(ctx context.Context, s *ent.Scoped, id int64) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		scope := l.Scope()
		// A deleted Connection is read-only to its owner (ADR 0100) and this module's reads hide it:
		// deleting it again is not found, where Discard would find no kept row to stamp.
		current, err := readConnection(ctx, scope, id, metadataFields)
		if err != nil {
			return err
		}
		used, err := senders(scope, id).Exist(ctx)
		if err != nil {
			return err
		}
		subscribed, err := topicSubscriptionsInUse(ctx, scope, id)
		if err != nil {
			return err
		}
		switch deleteBlocker(current, subscribed, used) {
		case DeleteBlockerManaged:
			return errManagedAction
		case DeleteBlockerTopicSubscriptions, DeleteBlockerSenders:
			return errInUse
		}
		// Archived senders retain their account reference for delivery history. Remove
		// the credentials and discard the Connection in the same transaction.
		if err := scope.Connection().UpdateOneID(id).SetAuthorizationEncrypted("").ClearGrantOperation().ClearGrantLeaseEndsAt().Exec(ctx); err != nil {
			return err
		}
		// Nothing runs or reads the streams of a discarded Connection, so their rows go with it.
		if _, err := scope.ConnectionImportStream().Delete().Where(connectionimportstream.ConnectionID(id)).Exec(ctx); err != nil {
			return err
		}
		if _, err := scope.ConnectionSyncRun().Delete().Where(connectionsyncrun.ConnectionID(id)).Exec(ctx); err != nil {
			return err
		}
		return scope.Connection().Discard(ctx, id, m.now())
	})
}

func deleteBlocker(current *ent.Connection, subscribed, hasSenders bool) DeleteBlocker {
	switch {
	case !current.CanDelete:
		return DeleteBlockerManaged
	case subscribed:
		return DeleteBlockerTopicSubscriptions
	case hasSenders:
		return DeleteBlockerSenders
	default:
		return ""
	}
}

func senders(s *ent.Scoped, id int64) *ent.IntegrationQuery {
	return s.Integration().Query().Where(integration.ConnectionIDEQ(id))
}
