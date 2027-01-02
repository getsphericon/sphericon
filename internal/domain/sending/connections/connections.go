// Package connections owns Workspace authorizations for Provider accounts.
package connections

import (
	"context"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adaudience"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/connectionsyncrun"
	"github.com/getsphericon/sphericon/ent/connectionsystemstate"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/connectionsubscribers"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/syncedrecords"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/connectionbounds"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/workspacebounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

var (
	ErrNotFound        = validation.NotFound("connections: connection not found", i18n.ErrorsConnectionNotFound)
	errSettingsChanged = validation.Conflict("connections: settings changed", i18n.ErrorsConnectionSettingsChanged)
	// ErrRevisionChanged means the edit was made on a revision the Connection has moved past (ADR
	// 0119).
	ErrRevisionChanged     = validation.Conflict("connections: connection changed since it was read", i18n.ErrorsConnectionRevisionChanged).Coded(validation.CodeRevisionChanged)
	errSettingsUnusable    = validation.Conflict("connections: settings unusable", i18n.ErrorsConnectionSettingsUnusable)
	errDifferentAccount    = validation.Conflict("connections: replacement account differs", i18n.ErrorsConnectionDifferentAccount)
	errReplacementRejected = validation.Conflict("connections: replacement authorization rejected", i18n.ErrorsConnectionReplacementRejected)
	// errAuthorizationRejected is the refusal of credentials the Provider's check rejected when they
	// were to be saved (ADR 0298).
	errAuthorizationRejected = validation.RefuseField(fieldname.Authorization, "connections: authorization rejected by the provider", i18n.ErrorsConnectionAuthorizationRejected)
	// errAccountSetup and errAccountUnsupported refuse an account to be saved for what is not its credentials.
	errAccountSetup       = validation.RefuseField(fieldname.Authorization, "connections: account not set up", i18n.ErrorsConnectionAccountSetup)
	errAccountUnsupported = validation.RefuseField(fieldname.Authorization, "connections: account unsupported", i18n.ErrorsConnectionAccountUnsupported)
	// ErrVerificationUnavailable is an executor or a Provider that did not answer.
	ErrVerificationUnavailable = validation.Unavailable("connections: authorization verification unavailable", i18n.ErrorsConnectionVerificationUnavailable)
	// errRequestRefused is a Provider that refused the question and said nothing of the account. It is of
	// the kind of no answer, so that whoever waits for one asks again and no event of a service is lost.
	errRequestRefused = validation.Unavailable("connections: the provider refused the request", i18n.ErrorsConnectionRequestRefused)
	errManagedAction  = validation.Denied("connections: managed action restricted", i18n.ErrorsConnectionManagedAction)
	errInUse          = validation.Conflict("connections: connection in use", i18n.ErrorsConnectionInUse)
)

type Module struct {
	ingestURL origin.Origin
	cipher    *secrets.Cipher
	catalog   *providercatalog.Module
	bus       *events.Bus
	now       func() time.Time
	executor  providerexecutor.Providers
	limits    *providerlimit.Module

	// records applies what the Import streams read.
	records *syncedrecords.Module
	// deliveries are what the Connections receive, which a pause keeps waiting.
	deliveries *businesseventdeliveries.Module
	// orders are what won deals make.
	orders *orders.Module
	// subscribers are whom the services say are subscribed.
	subscribers *connectionsubscribers.Module
}

// Deps is what the module is built over. Limits counts the sends through an account; Records
// applies the records of an Import stream.
type Deps struct {
	Cipher    *secrets.Cipher
	Catalog   *providercatalog.Module
	Bus       *events.Bus
	Now       func() time.Time
	IngestURL origin.Origin
	Executor  providerexecutor.Providers
	Limits    *providerlimit.Module
	Records   *syncedrecords.Module
	// Deliveries are the kept deliveries of Business events, which a resume queues.
	Deliveries *businesseventdeliveries.Module
	// Orders tells what the won deals of a CRM came to.
	Orders *orders.Module
	// Subscribers keeps whom the services say are subscribed and verifies them (ADR 0428).
	Subscribers *connectionsubscribers.Module
}

func New(deps Deps) *Module {
	return &Module{
		ingestURL: deps.IngestURL, cipher: deps.Cipher, catalog: deps.Catalog, bus: deps.Bus, now: deps.Now,
		executor: deps.Executor, limits: deps.Limits, records: deps.Records,
		deliveries: deps.Deliveries, orders: deps.Orders, subscribers: deps.Subscribers,
	}
}

type CreateInput struct {
	Name          string
	ProviderID    providers.ID
	Authorization providercatalog.Fields
}

func (m *Module) Create(ctx context.Context, s *scoped.Scoped, input CreateInput) (Account, error) {
	account, err := m.PrepareAccount(ctx, input)
	if err != nil {
		return Account{}, err
	}
	// An account-free Provider's account has no authorization to change.
	account.controls.ChangeAuthorization = !account.setup.AccountFree
	var row *ent.Connection
	err = m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) (err error) {
		row, err = m.insertAccount(ctx, ts, account)
		return err
	})
	return m.accountOrError(ctx, s, row, err)
}

type preparedCreate struct {
	name, sealed    string
	providerAccount string
	provider        providers.ID
	settingsVersion int32
	setup           providercatalog.Setup
	// authorization is the settings the account is made with, sealed in sealed.
	authorization map[string]string
	check         CheckReport
	// token is the sealed token the keys of a keyed account brought.
	token string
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

// sealAccount validates and seals a new account, whoever vouches for its credentials: authorization
// is what its setup makes of the settings given.
func (m *Module) sealAccount(ctx context.Context, name string, provider providers.ID, authorizationOf func(providercatalog.Setup) (map[string]string, error)) (preparedCreate, error) {
	name, err := validation.Name(name)
	if err != nil {
		return preparedCreate{}, err
	}
	setup, err := m.catalog.AccountSetup(ctx, provider)
	if err != nil {
		return preparedCreate{}, err
	}
	authorization, err := authorizationOf(setup)
	if err != nil {
		return preparedCreate{}, err
	}
	sealed, err := m.sealSettings(setup, authorization)
	if err != nil {
		return preparedCreate{}, err
	}
	prepared := preparedCreate{
		name: name, provider: provider, sealed: sealed, settingsVersion: narrow.Int32(int64(setup.Version)), setup: setup, authorization: authorization,
	}
	if exclusive(setup) {
		prepared.identity = setup.Account.IdentityValue(authorization)
	}
	return prepared, nil
}

// prepareCreate is sealAccount for credentials the Provider is asked about.
func (m *Module) prepareCreate(ctx context.Context, input CreateInput) (preparedCreate, error) {
	prepared, err := m.sealAccount(ctx, input.Name, input.ProviderID, func(setup providercatalog.Setup) (map[string]string, error) {
		return setup.JoinAccount(input.Authorization)
	})
	if err != nil {
		return preparedCreate{}, err
	}
	// Outside any transaction: the Provider is asked before the account is written.
	report, err := m.checkNewAuthorization(ctx, newAccount(prepared.setup, prepared.authorization))
	if err != nil {
		return preparedCreate{}, err
	}
	prepared.check, prepared.providerAccount, prepared.token = report.CheckReport, report.accountID, report.token
	return prepared, nil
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

func (m *Module) Get(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Connection, error) {
	return readConnection(ctx, s, id, metadataFields)
}

var oauthMetadataFields = append(slices.Clone(metadataFields), connection.FieldAuthorizationEncrypted)

func readDetails(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Connection, error) {
	row, err := s.Connection().Query().Where(connection.ID(id)).Select(oauthMetadataFields...).WithSystemState().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return row, err
}

// Details holds a Connection and the safe metadata for its OAuth grant.
type Details struct {
	Account       Account
	OAuthMetadata *OAuthMetadata
	// WaitingDeliveries is how many deliveries a paused Connection keeps for its resume.
	WaitingDeliveries int64
	// WonDeals is what the Connection says of won deals, nil when it does not hear of any.
	WonDeals *WonDeals
	// Subscribers is what the Connection says of the subscribers it brought, nil when it brought none and
	// nobody vouches for them.
	Subscribers *connectionsubscribers.Told
	// SubscribersUnread says that a new run of the import brings subscribers the Connection does not know of.
	SubscribersUnread bool
}

// Details reads the account and the last recorded grant.
func (m *Module) Details(ctx context.Context, s *scoped.Scoped, id int64) (Details, error) {
	row, err := readDetails(ctx, s, id)
	if err != nil {
		return Details{}, err
	}
	account, err := m.accountOrError(ctx, s, row, nil)
	if err != nil {
		return Details{}, err
	}
	metadata, err := m.oauthMetadata(row)
	// Keep the sealed authorization inside the Connections module.
	row.AuthorizationEncrypted, row.Edges.SystemState = "", nil
	if err != nil {
		return Details{}, err
	}
	var waiting int
	if row.Paused {
		if waiting, err = m.deliveries.CountWaiting(ctx, s, id); err != nil {
			return Details{}, err
		}
	}
	deals, err := m.wonDeals(ctx, s, row)
	if err != nil {
		return Details{}, err
	}
	subscribers, err := m.toldOfSubscribers(ctx, s, row)
	if err != nil {
		return Details{}, err
	}
	unread, err := m.subscribersUnread(ctx, s, row)
	if err != nil {
		return Details{}, err
	}
	return Details{
		Account: account, OAuthMetadata: metadata, WaitingDeliveries: int64(waiting), WonDeals: deals,
		Subscribers: subscribers, SubscribersUnread: unread,
	}, nil
}

func readConnection(ctx context.Context, s *scoped.Scoped, id int64, fields []string) (*ent.Connection, error) {
	row, err := s.Connection().Query().Where(connection.ID(id)).Select(fields...).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return row, err
}

// accountFields are the columns an account's authorization is opened from and edited against.
var accountFields = []string{
	connection.FieldProviderID, connection.FieldSettingsVersion, connection.FieldAuthorizationEncrypted,
	connection.FieldCanChangeAuthorization, connection.FieldProviderAccountID,
}

// bindingFields are what a check or a binding reads of a Connection before it knows how it authorizes.
var bindingFields = append(slices.Clone(accountFields), connection.FieldExternalAccount, connection.FieldPaused)

// readAccount reads a Connection that matches where with its sealed settings. With active set, a
// paused one is ErrNotFound.
func readAccount(ctx context.Context, s *scoped.Scoped, id int64, active bool, where ...predicate.Connection) (*ent.Connection, error) {
	query := s.Connection().Query().Where(connection.ID(id)).Where(where...)
	if active {
		query.Where(connection.Paused(false))
	}
	row, err := query.Select(accountFields...).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return row, err
}

// UpdateInput is an edit of a Connection: its name, a new authorization and its Provider limit
// (ADR 0327). A Provider limit that keeps leaves the stored one and clears to no limit.
type UpdateInput struct {
	// Revision is the Connection's revision the edit was made on (ADR 0119); nil names none, and the
	// last write wins (a frontend's write, ADR 0205).
	Revision      *int64
	Name          string
	Authorization providercatalog.Fields
	MaxPerSecond  patch.Field[int]
	MaxPerDay     patch.Field[int]
	// CountWonDeals turns "Count won deals as Orders" on or off (ADR 0426); nil keeps it.
	CountWonDeals *bool
	// VouchForSubscribers turns "treat the addresses of this service's subscribers as verified" on or off
	// (ADR 0428); nil keeps it. Only a person who manages the Workspace's integrations says it, in the frontend.
	VouchForSubscribers *bool
}

// PreparedUpdate is an edit of a Connection the Provider has answered for, ready to save.
type PreparedUpdate struct {
	id           int64
	revision     *int64
	name         string
	maxPerSecond patch.Field[int]
	maxPerDay    patch.Field[int]
	// countWonDeals is nil for an edit that keeps the setting.
	countWonDeals *bool
	// vouchForSubscribers is nil for an edit that keeps the setting.
	vouchForSubscribers *bool
	// previous is the sealed authorization the edit was checked against and sealed its replacement,
	// both blank when the edit keeps the authorization.
	previous, sealed string
	// token is the sealed token of new keys, blank for keys that stay and an account that has none.
	token string
	// version is the settings version of sealed.
	version  int32
	outdated *OutdatedSenders
}

// OutdatedSenders is what brings the senders of an account to the version its new authorization is made
// in, so that none has to be set up again.
type OutdatedSenders struct {
	// From is the version the account leaves.
	From   uint32
	Target SettingsTarget
}

// OutdatedSenders is nil when the edit leaves the account in the version it has.
func (p *PreparedUpdate) OutdatedSenders() *OutdatedSenders { return p.outdated }

// ReplacesAuthorization reports whether the edit stores a new authorization.
func (p *PreparedUpdate) ReplacesAuthorization() bool { return p.sealed != "" }

// authorizationChanges are the fields an edit gives a new value, with the account and its setup: none
// for an edit that leaves the authorization out. A blank field keeps the saved one, after its place is
// checked like any other's.
func (m *Module) authorizationChanges(ctx context.Context, s *scoped.Scoped, id int64, in providercatalog.Fields) (*ent.Connection, providercatalog.Setup, map[string]string, error) {
	if len(in.Values)+len(in.Secrets) == 0 {
		return nil, providercatalog.Setup{}, nil, nil
	}
	current, err := readAccount(ctx, s, id, false)
	if err != nil {
		return nil, providercatalog.Setup{}, nil, err
	}
	if !current.CanChangeAuthorization {
		return nil, providercatalog.Setup{}, nil, errManagedAction
	}
	setup, err := m.catalog.AccountSetup(ctx, current.ProviderID)
	if err != nil {
		return nil, providercatalog.Setup{}, nil, err
	}
	changes, err := setup.JoinAccount(in)
	if err != nil {
		return nil, providercatalog.Setup{}, nil, err
	}
	maps.DeleteFunc(changes, func(_ string, value string) bool { return value == "" })
	return current, setup, changes, nil
}

// PrepareUpdate checks an edit and asks the Provider about a new authorization, outside any
// transaction. The caller saves it with ApplyUpdate and renews the senders of the account
// (integrations.Module.UpdateConnection).
func (m *Module) PrepareUpdate(ctx context.Context, s *scoped.Scoped, id int64, input UpdateInput) (*PreparedUpdate, error) {
	name, err := validation.Name(input.Name)
	if err != nil {
		return nil, err
	}
	if err := checkProviderLimit(input.MaxPerSecond.Ptr(), input.MaxPerDay.Ptr()); err != nil {
		return nil, err
	}
	// Refused before the Provider is asked anything about new credentials, and again by the write.
	if input.Revision != nil {
		if err := requireRevision(ctx, s, id, *input.Revision); err != nil {
			return nil, err
		}
	}
	current, setup, changes, err := m.authorizationChanges(ctx, s, id, input.Authorization)
	if err != nil {
		return nil, err
	}
	if len(changes) == 0 {
		return &PreparedUpdate{id: id, revision: input.Revision, name: name, maxPerSecond: input.MaxPerSecond, maxPerDay: input.MaxPerDay, countWonDeals: input.CountWonDeals, vouchForSubscribers: input.VouchForSubscribers}, nil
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
			return nil, ErrVerificationUnavailable
		}
		if !setup.Account.SameIdentity(previous, authorization) {
			return nil, errDifferentAccount
		}
	}
	if setup.Keyed && !unusable && !setup.Account.SameIdentity(previous, authorization) {
		return nil, errDifferentAccount
	}
	sealed, err := m.sealEdited(setup, authorization, changes)
	if err != nil {
		return nil, err
	}
	account := newAccount(setup, authorization)
	account.ID, account.AccountID, account.sealed = id, current.ProviderAccountID, current.AuthorizationEncrypted
	report, err := m.checkEdited(ctx, s, account, previous)
	if err != nil {
		issue := report.Issue
		if errors.Is(err, errAuthorizationRejected) {
			issue = IssueInvalidCredentials
		}
		if issue != "" {
			if failure := m.recordConnectionSetupIssue(ctx, s, id, "rotateAuthorization", issue); failure != nil {
				return nil, failure
			}
		}
		return nil, err
	}
	if current.ProviderAccountID != "" && report.accountID != current.ProviderAccountID {
		return nil, errDifferentAccount
	}

	prepared := &PreparedUpdate{id: id, revision: input.Revision, name: name, maxPerSecond: input.MaxPerSecond, maxPerDay: input.MaxPerDay, countWonDeals: input.CountWonDeals, vouchForSubscribers: input.VouchForSubscribers, previous: current.AuthorizationEncrypted, sealed: sealed, token: report.token, version: narrow.Int32(int64(setup.Version))}
	if outdated {
		target, err := m.setupTarget(ctx, setup)
		if err != nil {
			return nil, err
		}
		prepared.outdated = &OutdatedSenders{From: from, Target: target}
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

// setupTarget is the version the setup writes, to translate settings to.
func (m *Module) setupTarget(ctx context.Context, setup providercatalog.Setup) (SettingsTarget, error) {
	manifest := m.manifestOf(ctx, setup.ProviderID)
	if manifest == nil {
		return SettingsTarget{}, ErrVerificationUnavailable
	}
	return SettingsTarget{Manifest: manifest, setup: setup}, nil
}

// translateAccount is the settings of an account of version from in the version the setup writes.
func (m *Module) translateAccount(ctx context.Context, setup providercatalog.Setup, from uint32, settings map[string]string) (map[string]string, error) {
	target, err := m.setupTarget(ctx, setup)
	if err != nil {
		return nil, err
	}
	translated, err := m.TranslateSettings(ctx, TranslateSettingsInput{Target: target, From: from, Values: settings})
	if err != nil {
		return nil, err
	}
	if translated.Fault != "" {
		return nil, errSettingsUnusable
	}
	return translated.Values, nil
}

// ApplyUpdate saves a prepared edit on the transaction s. A new authorization replaces only the one
// it was checked against, and a named revision only the Connection the edit was made on.
func (m *Module) ApplyUpdate(ctx context.Context, s *scoped.Scoped, p *PreparedUpdate) (*ent.Connection, error) {
	update := s.Connection().EditAt(p.id, p.revision).Where(connection.DiscardedAtIsNil()).SetName(p.name)
	p.maxPerSecond.Apply(update.SetMaxPerSecond, update.ClearMaxPerSecond)
	p.maxPerDay.Apply(update.SetMaxPerDay, update.ClearMaxPerDay)
	if p.countWonDeals != nil {
		if err := m.countWonDeals(ctx, s, p.id, *p.countWonDeals, update); err != nil {
			return nil, err
		}
	}
	if p.vouchForSubscribers != nil {
		if err := m.vouchForSubscribers(ctx, s, p.id, *p.vouchForSubscribers, update); err != nil {
			return nil, err
		}
	}
	if p.ReplacesAuthorization() {
		update.Where(connection.AuthorizationEncryptedEQ(p.previous)).SetAuthorizationEncrypted(p.sealed).SetSettingsVersion(p.version)
	}
	row, err := update.Refusing(ErrNotFound, ErrRevisionChanged, refuseDeleted, p.refuseReplaced).Save(ctx)
	if err != nil || !p.ReplacesAuthorization() {
		return row, err
	}
	// The account may be another one's: what the provider said of the old credentials goes with them.
	if err := m.RenewCredentials(ctx, s, row.ID); err != nil || p.token == "" {
		return row, err
	}
	return row, writeRefreshedGrant(ctx, s, row.ID, p.token)
}

func refuseDeleted(row *ent.Connection) error {
	if row.DiscardedAt != nil {
		return ErrNotFound
	}
	return nil
}

// refuseReplaced refuses a new authorization checked against one that was replaced meanwhile, unless
// the edit names a revision the Connection has moved past, which is the refusal then.
func (p *PreparedUpdate) refuseReplaced(row *ent.Connection) error {
	if p.ReplacesAuthorization() && row.AuthorizationEncrypted != p.previous && (p.revision == nil || *p.revision == row.Revision) {
		return errSettingsChanged
	}
	return nil
}

// requireRevision refuses an edit of the Connection id made on another revision than it is at.
func requireRevision(ctx context.Context, s *scoped.Scoped, id, revision int64) error {
	row, err := readConnection(ctx, s, id, []string{connection.FieldRevision})
	if err != nil {
		return err
	}
	if row.Revision != revision {
		return ErrRevisionChanged
	}
	return nil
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
	connection.FieldCanSetPause, connection.FieldCanDelete, connection.FieldExternalAccount,
	connection.FieldMaxPerSecond, connection.FieldMaxPerDay,
	connection.FieldProviderAccountID, connection.FieldWonDealsCountedSince, connection.FieldSubscribersVouchedSince,
	connection.FieldCreatedAt, connection.FieldRevision,
}

func (m *Module) SetPaused(ctx context.Context, s *scoped.Scoped, id int64, paused bool) (Account, error) {
	row, err := m.setPaused(ctx, s, id, paused)
	return m.accountOrError(ctx, s, row, err)
}

func (m *Module) setPaused(ctx context.Context, s *scoped.Scoped, id int64, paused bool) (*ent.Connection, error) {
	var row *ent.Connection
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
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
			return m.deliveries.QueueWaitingIn(ctx, l.Scope(), id)
		}
		return nil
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
	DeleteBlockerAdAudiences        DeleteBlocker = "adAudiences"
	DeleteBlockerSenders            DeleteBlocker = "senders"
)

type Dependencies struct {
	Senders            []*ent.Integration
	TopicSubscriptions bool
	AdAudiences        bool
	DeleteBlockedBy    DeleteBlocker
	// DiscardedDeliveries is how many waiting or failed deliveries deleting the Connection discards.
	DiscardedDeliveries int64
}

func (m *Module) Dependencies(ctx context.Context, s *scoped.Scoped, id int64) (Dependencies, error) {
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
	audiences, err := adAudiencesInUse(ctx, s, id)
	if err != nil {
		return Dependencies{}, err
	}
	discarded, err := m.deliveries.CountDiscardable(ctx, s, id)
	if err != nil {
		return Dependencies{}, err
	}
	return Dependencies{
		DiscardedDeliveries: int64(discarded),
		Senders:             rows,
		TopicSubscriptions:  subscribed,
		AdAudiences:         audiences,
		DeleteBlockedBy:     deleteBlocker(current, usesOf{subscribed: subscribed, adAudiences: audiences, senders: len(rows) > 0}),
	}, nil
}

func (m *Module) Delete(ctx context.Context, s *scoped.Scoped, id int64) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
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
		audiences, err := adAudiencesInUse(ctx, scope, id)
		if err != nil {
			return err
		}
		switch deleteBlocker(current, usesOf{subscribed: subscribed, adAudiences: audiences, senders: used}) {
		case DeleteBlockerManaged:
			return errManagedAction
		case DeleteBlockerTopicSubscriptions, DeleteBlockerAdAudiences, DeleteBlockerSenders:
			return errInUse
		}
		// No Member reaches the deliveries of a discarded Connection, so none is left unsettled. They are
		// locked before the Connection is written.
		if err := m.deliveries.SettleAllIn(ctx, scope, id); err != nil {
			return err
		}
		// Before the authorization the release needs is cleared.
		if err := m.queueCallbackRelease(ctx, l, id); err != nil {
			return err
		}
		// Archived senders retain their account reference for delivery history. Remove
		// the credentials and discard the Connection in the same transaction.
		if err := scope.Connection().UpdateOneID(id).SetAuthorizationEncrypted("").Exec(ctx); err != nil {
			return err
		}
		if _, err := scope.ConnectionSystemState().Delete().Where(connectionsystemstate.ConnectionID(id)).Exec(ctx); err != nil {
			return err
		}
		// Nothing runs or reads the streams of a discarded Connection, so their rows go with it.
		if _, err := scope.ConnectionImportStream().Delete().Where(connectionimportstream.ConnectionID(id)).Exec(ctx); err != nil {
			return err
		}
		if _, err := scope.ConnectionSyncRun().Delete().Where(connectionsyncrun.ConnectionID(id)).Exec(ctx); err != nil {
			return err
		}
		// Nobody vouches for the subscribers of a deleted Connection: it is as if the setting was turned off.
		if err := m.subscribers.QueueSettleIn(ctx, scope, id, false); err != nil {
			return err
		}
		return scope.Connection().Discard(ctx, id, m.now())
	})
}

// adAudiencesInUse tells whether any Ad audience keeps a list through the Connection, or has one
// still to be deleted there (ADR 0402).
func adAudiencesInUse(ctx context.Context, s *scoped.Scoped, connectionID int64) (bool, error) {
	return s.AdAudience().Query().Where(adaudience.ConnectionID(connectionID)).Exist(ctx)
}

// usesOf is what uses a Connection.
type usesOf struct{ subscribed, adAudiences, senders bool }

func deleteBlocker(current *ent.Connection, uses usesOf) DeleteBlocker {
	switch {
	case !current.CanDelete:
		return DeleteBlockerManaged
	case uses.subscribed:
		return DeleteBlockerTopicSubscriptions
	case uses.adAudiences:
		return DeleteBlockerAdAudiences
	case uses.senders:
		return DeleteBlockerSenders
	default:
		return ""
	}
}

func senders(s *scoped.Scoped, id int64) *ent.IntegrationQuery {
	return s.Integration().Query().Where(integration.ConnectionIDEQ(id))
}
