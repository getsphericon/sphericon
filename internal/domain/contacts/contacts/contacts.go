// Package contacts is the one place a Contact is created, updated or upserted
// (ADR 0016). Every surface — the /ui SPA API, the external /api, the tracker's
// Identify — hands it Attributes and gets back a Contact or a domain error; none
// re-implements what lies between "this person is wanted" and "the row is
// committed":
//
//   - alias-key normalization and resolution (subject_id, email, phone — ADR 0002);
//   - declared-by-use Custom fields (ADR 0006);
//   - the transaction, and the contact.created event published inside it so the
//     event is committed iff the row is (Automations enroll off it);
//   - domain errors (ErrNotFound, ErrEmailTaken and its kin, ErrIdentityRequired),
//     sentinel refusals the server's error handler answers alike on every surface.
//
// The Contact intake of an import (UpsertBatch) is the module's too: each row upserts its Contact
// and records the SMS Confirmation it carries (confirmations) in one transaction (ADR 0112).
//
// There is no repository layer over ent: the module uses the Workspace-scoped ent
// client (ADR 0017) it is handed, and writes no Workspace predicate.
package contacts

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/tagname"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/addresscheck"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// Alias key fields, as the conflict of each names it.
const (
	FieldEmail     = "email"
	FieldPhone     = "phone"
	FieldSubjectID = "subject_id"
)

// ErrNotFound means the Contact does not exist in the Workspace.
var ErrNotFound = validation.NotFound("contacts: contact not found", i18n.ErrorsContactNotFound)

// ErrRevisionChanged means the update was made on a revision the Contact has moved past (ADR
// 0119): someone, or something (an Identify, an import, a Tag a Rule or an Automation applied),
// wrote it since the client read it. Nothing is written.
var ErrRevisionChanged = validation.Conflict("contacts: contact changed since it was read", i18n.ErrorsContactRevisionChanged).Coded(validation.CodeRevisionChanged)

// ErrIdentityRequired means an upsert was given none of the alias keys, so there is
// nothing to resolve or anchor a Contact by.
var ErrIdentityRequired = validation.Refuse("contacts: subject_id, email or phone is required", i18n.ErrorsContactIdentityRequired)

// An alias key already held by another Contact of the Workspace, one per key: the answer names
// the key's field.
var (
	ErrEmailTaken     = validation.ConflictField(FieldEmail, "contacts: email already exists", i18n.ErrorsEmailExists)
	ErrPhoneTaken     = validation.ConflictField(FieldPhone, "contacts: phone already exists", i18n.ErrorsPhoneExists)
	ErrSubjectIDTaken = validation.ConflictField(FieldSubjectID, "contacts: subject_id already exists", i18n.ErrorsSubjectIdExists)
)

// A phone that cannot be stored in E.164 (ADR 0075), refused like an invalid email.
var (
	ErrPhoneInvalid         = validation.RefuseField(FieldPhone, "contacts: phone is not a phone number", i18n.ErrorsPhoneInvalid)
	ErrPhoneCountryRequired = validation.RefuseField(FieldPhone, "contacts: phone has no country code and the contact no country", i18n.ErrorsPhoneCountryRequired)
	ErrPhoneExtension       = validation.RefuseField(FieldPhone, "contacts: phone has an extension", i18n.ErrorsPhoneExtension)
)

// ErrEmailDomainNoMail means a Contact intake row brings an address new to the Workspace whose
// domain cannot receive mail (ADR 0117): it does not exist, has no mail exchanger or publishes a
// null MX.
var ErrEmailDomainNoMail = validation.RefuseField(FieldEmail, "contacts: the email's domain does not accept mail", i18n.ErrorsEmailDomainNoMail)

// constraints are the unique constraints of the Contact's tables (ADR 0106): an alias key is the
// Workspace's once, so a key another Contact holds is its conflict; a Custom field definition is
// written only by EnsureCustomFields, whose insert does nothing on a key the Workspace has.
var constraints = db.Declare(
	db.Refusal("contacts_subject_id_workspace_id", ErrSubjectIDTaken),
	db.Refusal("contacts_email_workspace_id", ErrEmailTaken),
	db.Refusal("contacts_phone_workspace_id", ErrPhoneTaken),
	db.Fault("custom_fields_workspace_id_key", "a definition is inserted ON CONFLICT (workspace_id, key) DO NOTHING, and its key never changes"),
)

// Attributes are the writable attributes of a new Contact. A nil pointer (or nil CustomFields)
// means "not given": the Contact has none.
type Attributes struct {
	SubjectID, Email, Phone       *string
	FirstName, LastName, TimeZone *string
	// Country is an ISO 3166-1 alpha-2 code and Locale a BCP 47 tag, both stored canonical.
	Country, Locale, City, Avatar *string
	Birthday                      *time.Time
	// EmailVerified is what the write says of Email, which starts out not verified (ADR 0428).
	EmailVerified EmailVerified
	// CustomFields are declared by use (ADR 0006) and stored typed.
	CustomFields map[string]any
}

// Core is a patch of a Contact's core attributes (ADR 0072): a field that keeps leaves the stored
// value, a clear drops it, a set replaces it.
type Core struct {
	FirstName, LastName, TimeZone patch.Field[string]
	Country, Locale, City, Avatar patch.Field[string]
	Birthday                      patch.Field[time.Time]
}

// CreateInput is a new Contact: its Attributes and the Tags it is given, created on first use.
type CreateInput struct {
	Attributes

	Tags []string `json:"tags,omitempty"`
}

// UpdateInput is a patch of a Contact (JSON Merge Patch): a field that keeps leaves the stored
// value, a clear drops it. ADR 0002 keeps every alias key optional, so clearing even the last one
// is valid; an alias key set blank keeps the stored one. A set CustomFields replaces the stored
// set, CustomFieldEdits change the values of their keys alone, and set Tags become the Contact's
// complete tag set.
type UpdateInput struct {
	Core

	// Revision is the Contact's revision the edit was made on (ADR 0119); nil names none, and the
	// last write wins (ADR 0205).
	Revision *int64

	// Origin is the door the edit came through: the frontend (createdvia.Manual) or the
	// external API (createdvia.API). The edit is counted under it (ADR 0260); every caller
	// names it, and an edit without one is refused.
	Origin createdvia.Via

	SubjectID, Email, Phone patch.Field[string]
	// EmailVerified is what the edit says of the address the Contact holds after it (ADR 0428). An
	// edit that changes the address and says nothing leaves the new one not verified.
	EmailVerified EmailVerified
	CustomFields  patch.Field[map[string]any]
	// CustomFieldEdits are the values a Member changed in the frontend, by key (ADR 0415,
	// editedFields): nil or a blank text clears one, and a key left out keeps its value.
	CustomFieldEdits map[string]any
	Tags             patch.Field[[]string]
}

// UpsertInput is a Contact asserted by the external API's upsert or the tracker's Identify (ADR
// 0072). Its alias keys resolve the Contact and fill only those it has none of (ADR 0002), its Core
// overwrites, and its CustomFields merge into the stored set. The guesses are the browser's time
// zone and language: they set an attribute only while the Contact has none and the Core leaves it.
type UpsertInput struct {
	Core

	SubjectID, Email, Phone *string
	// EmailVerified is what the write says of the address it names; only a clear may speak of the one
	// the Contact holds (ADR 0428). It goes with an Email the write leaves out, and a Contact whose
	// address stays another one is not touched by it.
	EmailVerified                  EmailVerified
	GuessedTimeZone, GuessedLocale *string
	CustomFields                   map[string]any
	// Traits are a write's raw traits, split by the module into the core attributes they assert and
	// the Custom fields (FromTraits) and added to Core and CustomFields.
	Traits map[string]any
	// ServerOnly marks a write through a server-only Event source, the one fact about the source
	// the module cannot read from it: with the source it decides whether an unknown Custom field
	// the write names is declared by use or dropped (declaresByUse, ADR 0258). It is independent
	// of Claimed.
	ServerOnly bool

	// Claimed marks an assertion nobody proved: an Identify through the public collect key
	// without the customer's proof (ADR 0171). Its keys still resolve or create the Contact, and
	// a Contact it creates gets everything but a Verified address (EmailVerified is dropped, ADR 0428);
	// a Contact that exists gains no alias key and only the attributes and Custom fields it has no
	// value of, never a replaced or cleared one.
	Claimed bool

	// VouchedKeys marks a write the customer's server vouches for: an Identify through a
	// server-only Event source, a proven Identify and the external API's batch upsert (ADR 0265).
	// When the Contact the write finds holds the same SubjectID the write sends, the write's
	// Email and Phone replace the Contact's instead of only filling a key it lacks. A new key
	// another Contact holds is left out and the Result carries WarningKeysNameTwoContacts. A nil
	// key clears nothing, and the SubjectID is never replaced. Off, as for a claim, a form
	// submit, a CSV import and every other caller, an alias key fills only.
	VouchedKeys bool

	// LeavesOutBadPhone writes the rest of an assertion whose phone cannot be read when another alias
	// key names the Contact: the tracker's Identify (ADR 0356) and a Business event's claim, whose phone
	// is what a person typed.
	// The Result then says PhoneLeftOut. A phone that is the only key is refused as it is elsewhere.
	LeavesOutBadPhone bool

	// PhoneNotText says the assertion carried a phone that is no text, such as a JSON number, so
	// Phone is nil. It is left out as a phone that cannot be read is, and the Result says
	// PhoneLeftOut: no phone is guessed from it. A Business event's claim and an Event source's
	// Identify set it.
	PhoneNotText bool

	// userID is the Instance's User the write is of (UpsertUserIn), 0 for every other write: the
	// Contact it writes refers to them, and it is counted as the Instance's own.
	userID int64
}

// Proven sets how the write stands: a proven one is vouched for by the customer's server (a proven
// Identify, a server-only Event source), any other is a claim nobody proved (ADR 0171, ADR 0265).
// It is the one place the two flags are decided together.
func (in UpsertInput) Proven(proven bool) UpsertInput {
	in.Claimed, in.VouchedKeys = !proven, proven
	return in
}

// Result is the outcome of an Upsert.
type Result struct {
	Contact *ent.Contact
	// Created is true when no Contact matched and a new one was made.
	Created bool
	// Phone is the phone the upsert asserted, in E.164 (read with a country as upsertedPhone
	// reads it), nil when it asserted none. It is not the Contact's when the Contact had one
	// already: an upsert fills an alias key, never overwrites it.
	Phone *string
	// PhoneLeftOut is true when the upsert asserted a phone that cannot be read and wrote the rest
	// without it (UpsertInput.LeavesOutBadPhone, UpsertInput.PhoneNotText).
	PhoneLeftOut bool
	// Warnings are what of a Contact intake row the importer should see (ADR 0117, ADR 0138): a
	// disposable address, a role's, a likely typo, a consent time dropped, a new address left not
	// verified. The Contact intake sets these;
	// UpsertIn sets WarningPhoneConsentNotCarried too.
	Warnings []Warning
	// SuggestedEmail is the row's address with its likely typo corrected, set with
	// WarningEmailTypo and empty otherwise. Only the Contact intake sets it (ADR 0238).
	SuggestedEmail string
	// DroppedTraits are the traits of core attributes the upsert left out. Only Upsert and UpsertIn
	// set them.
	DroppedTraits []DroppedTrait
	// Kept is true when a Contact intake row that only adds new Contacts found the Contact it names
	// and left it as it was but for the refusals the row carries (ImportInput.OnlyAddNew).
	Kept bool
	// leftOut says which of the write's email and phone it left out because another Contact holds
	// it (ADR 0265): the row's consent for it is not recorded, since the Contact does not hold it.
	leftOut keysLeftOut
	// replacedPhone is the phone the write replaced with another one, "" when it replaced none
	// (a filled, cleared or kept phone replaces nothing): the one warnPhoneConsent looks at.
	replacedPhone string
	// emailNotVerified is true when the write gave the Contact an address it did not have and left it
	// not verified: what the Contact intake warns of (WarningEmailNotVerified).
	emailNotVerified bool
}

// Creation is the outcome of a Create: the Contact, the likely typo of its address (ADR
// 0238), the one trait of it a create warns of, and whether the address is left not verified. ADR
// 0117's traits are the Contact intake's alone.
type Creation struct {
	AddressTraits

	Contact *ent.Contact
	// EmailNotVerified is true when the new Contact has an address nobody said is the person's (ADR
	// 0428): what WarningEmailNotVerified is on a row of the Contact intake.
	EmailNotVerified bool
}

// keysLeftOut says which alias keys of a vouched write were left out as another Contact's.
type keysLeftOut struct{ email, phone bool }

// Module is the contacts module.
type Module struct {
	bus   *events.Bus
	tags  *tags.Module
	locks *contactlock.Module
	// states reads the Channel states a list of Contacts shows (ADR 0213).
	states *eligibility.Module
	// confirmations records the SMS consent an intake row carries.
	confirmations *confirmations.Module
	// optOuts carries the Unsubscribes of a destination to the one that replaces it (ADR 0265).
	optOuts *unsubscribes.Module
	mail    addresscheck.Resolver
	// now is the Instance clock a date a Contact holds is written by (keepDates).
	now func() time.Time
}

// New builds the module. The bus opens the transaction of a change and publishes its System events
// in the transaction its scope is bound to; catalogue is the Tags a Contact is given from; confs
// records the SMS consent an intake row carries, over the same bus, dated by its clock: when it
// reached the Workspace (ADR 0154); optOuts
// carries a destination's Unsubscribes to the one that replaces it (ADR 0265); mail is the
// DNS the Contact intake reads an address's domain from (ADR 0117), nil when there is none, so
// every domain is Unknown and the intake refuses no address for its domain; now is the Instance
// clock the dates a Contact holds are written by.
func New(bus *events.Bus, catalogue *tags.Module, confs *confirmations.Module, optOuts *unsubscribes.Module, mail addresscheck.Resolver, now func() time.Time) *Module {
	return &Module{bus: bus, tags: catalogue, locks: contactlock.New(), states: eligibility.New(), confirmations: confs, optOuts: optOuts, mail: mail, now: now}
}

// Create makes a Contact from the given door (its Created via, kept for good), gives it its
// Tags and publishes contact.created in one transaction, and returns it with its Tags. An alias
// key already taken in the Workspace yields its conflict (ErrEmailTaken and its kin). An address
// that looks like a typo is stored as given and its Creation carries the warning and the
// suggestion.
func (m *Module) Create(ctx context.Context, s *scoped.Scoped, via createdvia.Via, in CreateInput) (Creation, error) {
	attrs := in.normalized()
	var err error
	if attrs.Email, err = checked(attrs.Email, attrs.bounded()); err != nil {
		return Creation{}, err
	}
	if attrs.Phone, err = e164(attrs.Phone, attrs.Country); err != nil {
		return Creation{}, err
	}
	email := emailOf(attrs.Email)
	verified, err := m.verification(nil, email, email, attrs.EmailVerified)
	if err != nil {
		return Creation{}, err
	}
	var c *ent.Contact
	err = m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		typed, err := m.EnsureCustomFields(ctx, ts, attrs.CustomFields)
		if err != nil {
			return err
		}
		q := ts.Contact().Create().
			SetNillableSubjectID(attrs.SubjectID).
			SetNillableEmail(email).
			SetNillablePhone(attrs.Phone).
			SetNillableFirstName(attrs.FirstName).
			SetNillableLastName(attrs.LastName).
			SetNillableTimeZone(attrs.TimeZone).
			SetNillableCountry(attrs.Country).
			SetNillableLocale(attrs.Locale).
			SetNillableBirthday(attrs.Birthday).
			SetNillableCity(attrs.City).
			SetNillableAvatar(attrs.Avatar).
			SetCreatedVia(via)
		createVerification(q, verified)
		if len(typed) > 0 {
			q = q.SetCustomFields(typed)
		}
		if c, err = (contactWrite{module: m, origin: intakemetrics.OriginOf(via), record: true}).save(ctx, ts, nil, q.Save, Core{}); err != nil {
			return err
		}
		if len(in.Tags) == 0 {
			return nil
		}
		return m.setTagsIn(ctx, ts, c, in.Tags)
	})
	if err != nil {
		return Creation{}, db.NotFoundAs(err, ErrNotFound)
	}
	created, err := m.Get(ctx, s, c.ID)
	if err != nil {
		return Creation{}, err
	}
	address := lo.FromPtr(created.Email).String()
	return Creation{Contact: created, AddressTraits: typoTraits(address), EmailNotVerified: leavesUnverified(nil, created)}, nil
}

// Update applies a patch to a Contact, its Tags included, in one transaction and returns it with
// its Tags; each profile field and Tag it changes is recorded as its System event. ErrNotFound when
// the Contact is not in the Workspace, and ErrRevisionChanged when it moved past the revision the
// edit was made on (ADR 0119): compared under the Contact lock every writer takes before anything
// else is checked, and again by the write, which is made on that revision.
func (m *Module) Update(ctx context.Context, s *scoped.Scoped, id int64, in UpdateInput) (*ent.Contact, error) {
	in = in.normalized()
	if err := contact.CreatedViaValidator(in.Origin); err != nil {
		return nil, fmt.Errorf("contacts: an edit names the origin it came through: %w", err)
	}
	if _, err := checked(in.Email.Ptr(), in.bounded()); err != nil {
		return nil, err
	}
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		// Read under the update's lock, so the Custom fields compared are the ones it replaces.
		locked, err := m.locks.Lock(ctx, ts, id)
		if err != nil {
			return err
		}
		before := locked.Contact()
		if in.Revision != nil && before.Revision != *in.Revision {
			return ErrRevisionChanged
		}
		phone, err := patchedPhone(in, before.Country)
		if err != nil {
			return err
		}
		email := emailPatch(in.Email)
		verified, err := m.verification(before, email.Over(before.Email), email.Ptr(), in.EmailVerified)
		if err != nil {
			return err
		}
		q := ts.Contact().EditAt(id, in.Revision).Refusing(ErrNotFound, ErrRevisionChanged)
		in.SubjectID.Apply(q.SetSubjectID, q.ClearSubjectID)
		email.Apply(q.SetEmail, q.ClearEmail)
		WriteVerification(q, before, verified)
		phone.Apply(q.SetPhone, q.ClearPhone)
		applyCore(q, in.Core)
		if fields, ok := in.CustomFields.Get(); ok {
			typed, err := m.EnsureCustomFields(ctx, ts, fields)
			if err != nil {
				return err
			}
			q.SetCustomFields(typed)
		}
		if in.CustomFields.IsClear() {
			q.ClearCustomFields()
		}
		if len(in.CustomFieldEdits) > 0 {
			edited, err := editedFields(ctx, ts, before.CustomFields, in.CustomFieldEdits)
			if err != nil {
				return err
			}
			q.SetCustomFields(edited)
		}
		after, err := (contactWrite{module: m, origin: intakemetrics.OriginOf(in.Origin), record: true}).save(ctx, ts, before, q.Save, in.Core)
		if err != nil {
			return err
		}
		names, ok := in.Tags.Get()
		if !ok {
			return nil
		}
		return m.setTagsIn(ctx, ts, after, names)
	})
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	return m.Get(ctx, s, id)
}

// Upsert resolves the Contact by any present alias key (subject_id, email, phone)
// or creates one. On an existing Contact a missing alias key is filled (identity is
// additive), the core attributes given overwrite and null clears them (ADR 0072), the
// Custom fields merge, and its Created via stays what it was: via only names the door
// of a Contact this call creates. ErrIdentityRequired when no alias key is given.
func (m *Module) Upsert(ctx context.Context, s *scoped.Scoped, via createdvia.Via, in UpsertInput) (Result, error) {
	var res Result
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		var err error
		res, err = m.UpsertIn(ctx, ts, via, in)
		return err
	})
	if err != nil {
		return Result{}, db.NotFoundAs(err, ErrNotFound)
	}
	return res, nil
}

// changes says whether an upsert records the changes of the Custom fields it writes (every upsert
// does but an import's, importIn) and whether it writes into a Contact it finds at all (an import
// that only adds new Contacts does not).
type changes int

const (
	recordChanges changes = iota
	importChanges
	importNewOnly
)

// importSummary counts the rows of one import.
type importSummary struct {
	Created, Updated, Failed int
}

// The keys of a Contact import's Audit diff: the counts of its rows, a shape of the Audit log's own.
const (
	importDiffCreated = "created"
	importDiffUpdated = "updated"
	importDiffFailed  = "failed"
)

// recordImport records one contact.import Audit entry for a whole import: the actor of
// s and the row counts, never a Contact or a value. The Contact intake writes its rows through
// an unaudited scope (events.Unaudited) so only this entry reaches the log.
func (m *Module) recordImport(ctx context.Context, s *scoped.Scoped, sum importSummary) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return m.bus.RecordAuditIn(ctx, ts, &events.AuditEntry{
			WorkspaceID: ts.WorkspaceID(),
			Actor:       s.Actor(),
			Action:      auditaction.ContactImport,
			TargetType:  contact.Label,
			Diff: map[string]any{
				importDiffCreated: sum.Created,
				importDiffUpdated: sum.Updated,
				importDiffFailed:  sum.Failed,
			},
		})
	})
}

// UpsertIn is Upsert inside a transaction the caller already owns (s is bound to a transaction
// the module's bus opened), for flows that bind more rows to the Contact atomically — the
// tracker's Identify. It publishes contact.created when it creates, and contact.field_changed for
// each profile field whose value it changes, in that transaction. The write carries no consent, so
// a replaced phone that had a Confirmation is warned of at once (WarningPhoneConsentNotCarried).
func (m *Module) UpsertIn(ctx context.Context, s *scoped.Scoped, via createdvia.Via, in UpsertInput) (Result, error) {
	// Split here, so that the Result tells what the split dropped.
	in, dropped := withTraits(in)
	// A server-only Event source's Identify that verifies an address it does not name is stored
	// without the word, and told of it, where any other write is refused (a claim's is ignored).
	if via == createdvia.EventSource && !in.Claimed && verifiesUnnamed(in.EmailVerified, emailOf(in.normalized().Email)) {
		in.EmailVerified = patch.Keep[emailverifiedvia.Via]()
		dropped = append(dropped, DroppedTrait{Name: fieldname.EmailVerified, Value: true})
	}
	res, err := m.upsertIn(ctx, s, via, in, recordChanges)
	if err != nil {
		return Result{}, err
	}
	if err := m.warnPhoneConsent(ctx, s, &res); err != nil {
		return Result{}, err
	}
	res.DroppedTraits = dropped
	return res, nil
}

// warnPhoneConsent adds WarningPhoneConsentNotCarried to res when the write replaced a phone that had
// a Confirmation and the new phone has none now (ADR 0274). It reads the Confirmations once the
// write's own consent is recorded, so consent sent with the new number counts. A Confirmation is
// for a number, so none is carried; the old number keeps its own.
func (m *Module) warnPhoneConsent(ctx context.Context, s *scoped.Scoped, res *Result) error {
	if res.replacedPhone == "" {
		return nil
	}
	standing := func(channel channels.Channel, number string) (bool, error) {
		return s.Confirmation().Query().Where(confirmation.ChannelEQ(channel), confirmation.DestinationEQ(number)).Exist(ctx)
	}
	for _, channel := range channels.PhoneKeyed() {
		had, err := standing(channel, res.replacedPhone)
		if err != nil {
			return err
		}
		if !had {
			continue
		}
		has, err := standing(channel, *res.Contact.Phone)
		if err != nil {
			return err
		}
		if !has {
			res.Warnings = append(res.Warnings, WarningPhoneConsentNotCarried)
			return nil
		}
	}
	return nil
}

// importIn is UpsertIn for one row of an import (ADR 0022), inside the row's transaction of the
// Contact intake (UpsertBatch, Import): it brings earlier state rather than something happening now, so it records no
// contact.field_changed (#897). With mode.onlyNew it leaves a Contact the row resolves to as it is
// (Result.Kept, ADR 0138); with mode.rankKeys a row whose keys name two Contacts is written to the
// one their rank picks, without the keys of the other (WarningKeysNameTwoContacts). Its refusals are the domain errors Upsert returns (ErrEmailTaken and its
// kin, ErrNotFound).
func (m *Module) importIn(ctx context.Context, s *scoped.Scoped, via createdvia.Via, in UpsertInput, mode intakeMode) (Result, error) {
	ch := importChanges
	if mode.onlyNew {
		ch = importNewOnly
	}
	twoContacts := false
	if mode.rankKeys {
		var err error
		if in, err = withReadablePhone(ctx, s, in); err != nil {
			return Result{}, err
		}
		if in, twoContacts, err = rankedKeys(ctx, s, in); err != nil {
			return Result{}, err
		}
	}
	res, err := m.upsertIn(ctx, s, via, in, ch)
	if err != nil {
		return Result{}, db.NotFoundAs(err, ErrNotFound)
	}
	if twoContacts {
		res.Warnings = append(res.Warnings, WarningKeysNameTwoContacts)
	}
	return res, nil
}

// prepared is in as an upsert writes it, or its refusal: normalized, with an alias key
// (ErrIdentityRequired) and its address and attributes within the contract's bounds.
func prepared(in UpsertInput) (UpsertInput, error) {
	in = in.normalized()
	if lo.FromPtr(in.SubjectID) == "" && in.Email == nil && in.Phone == nil {
		return in, ErrIdentityRequired
	}
	email, err := checked(in.Email, in.bounded())
	if err != nil {
		return in, err
	}
	in.Email = email
	return in, nil
}

// upsertIn is Upsert in the transaction s is bound to, of an input whose Traits UpsertIn has split
// (an import's row has none). An import's (ch other than recordChanges)
// refuses a Custom field value its field's type does not read (checkFieldTypes, ADR 0138).
func (m *Module) upsertIn(ctx context.Context, s *scoped.Scoped, via createdvia.Via, in UpsertInput, ch changes) (Result, error) {
	in, err := prepared(in)
	if err != nil {
		return Result{}, err
	}
	if in.Claimed {
		in.EmailVerified = patch.Keep[emailverifiedvia.Via]()
	}
	phone, err := upsertedPhone(ctx, s, in)
	phoneLeftOut := in.LeavesOutBadPhone && validation.IsRefusal(err) && (lo.FromPtr(in.SubjectID) != "" || in.Email != nil)
	if err != nil && !phoneLeftOut {
		return Result{}, err
	}
	in.Phone = phone
	phoneLeftOut = phoneLeftOut || (in.PhoneNotText && phone == nil)
	defined, err := fieldTypes(ctx, s, in.CustomFields)
	if err != nil {
		return Result{}, err
	}
	if !declaresByUse(via, in) {
		in.CustomFields = lo.PickByKeys(in.CustomFields, lo.Keys(defined))
	}
	if ch != recordChanges {
		if err := refuseFieldTypes(in.CustomFields, defined); err != nil {
			return Result{}, err
		}
	}
	typed, err := ensureFields(ctx, s, in.CustomFields, defined)
	if err != nil {
		return Result{}, err
	}

	var existing *ent.Contact
	var emailLeftOut bool
	origin := intakemetrics.OriginOf(via)
	if in.userID == 0 {
		existing, err = resolve(ctx, s, in.keys())
	} else {
		origin = intakemetrics.OriginInstance
		existing, in, emailLeftOut, err = userTarget(ctx, s, in)
	}
	if err != nil {
		return Result{}, err
	}
	if existing != nil && ch == importNewOnly {
		return Result{Contact: existing, Phone: in.Phone, PhoneLeftOut: phoneLeftOut, Kept: true}, nil
	}
	write := contactWrite{module: m, origin: origin, record: ch == recordChanges}
	if existing != nil {
		res, err := write.enrich(ctx, s, existing.ID, in, typed)
		if err != nil {
			return Result{}, err
		}
		res.Phone, res.PhoneLeftOut = in.Phone, phoneLeftOut
		if res.leftOut.email || res.leftOut.phone {
			res.Warnings = []Warning{WarningKeysNameTwoContacts}
		}
		return res, nil
	}

	email := emailOf(in.Email)
	verified, err := m.verification(nil, email, email, heard(intakemetrics.OriginOf(via), email, in.EmailVerified))
	if err != nil {
		return Result{}, err
	}
	q := s.Contact().Create().
		SetNillableSubjectID(in.SubjectID).
		SetNillableEmail(email).
		SetNillablePhone(in.Phone).
		SetCreatedVia(via)
	if in.userID != 0 {
		q.SetUserID(in.userID)
	}
	createVerification(q, verified)
	createCore(q, in.withGuesses(nil, nil))
	if len(typed) > 0 {
		q.SetCustomFields(typed)
	}
	c, err := write.save(ctx, s, nil, q.Save, Core{})
	if err != nil {
		return Result{}, err
	}
	res := Result{
		Contact: c, Created: true, Phone: in.Phone, PhoneLeftOut: phoneLeftOut, emailNotVerified: leavesUnverified(nil, c),
	}
	if emailLeftOut {
		res.Warnings = []Warning{WarningKeysNameTwoContacts}
	}
	return res, nil
}

// contactWrite holds the origin and event policy of a Contact write, including any retries.
type contactWrite struct {
	module *Module
	origin intakemetrics.Origin
	record bool
}

// save saves a Contact through save, under the constraints' refusals (ErrEmailTaken and its
// kin), then does what every writer of a Contact owes: its dates kept (keepDates), contact.created
// for a Contact new to the Workspace (before nil), email.verified for an address that became
// verified (publishVerified), and, when record, each profile field it changed
// recorded (publishFieldChanges). origin is the door the write came through, the one it is counted
// under once the transaction committed (intakemetrics.ContactWriteIn, ADR 0260): created for a new
// Contact, updated for one that existed.
func (w contactWrite) save(ctx context.Context, s *scoped.Scoped, before *ent.Contact, persist func(context.Context) (*ent.Contact, error), core Core) (*ent.Contact, error) {
	var c *ent.Contact
	if err := constraints.Write(ctx, s, func() (err error) { c, err = persist(ctx); return err }); err != nil {
		return nil, err
	}
	if err := w.module.keepDates(ctx, s, before, c); err != nil {
		return nil, err
	}
	var fieldsBefore map[string]any
	if before == nil {
		if err := w.module.publishCreated(ctx, s, c); err != nil {
			return nil, err
		}
		intakemetrics.ContactWriteIn(ctx, s, intakemetrics.OpCreated, w.origin)
	} else {
		fieldsBefore = before.CustomFields
		if err := w.module.followDestinations(ctx, s, before, c); err != nil {
			return nil, err
		}
		intakemetrics.ContactWriteIn(ctx, s, intakemetrics.OpUpdated, w.origin)
	}
	// Whatever record says: an import records it too, as history under its cause.
	if err := w.module.publishVerified(ctx, s, before, c); err != nil {
		return nil, err
	}
	if !w.record {
		return c, nil
	}
	if before != nil {
		if err := w.module.publishCoreChanges(ctx, s, before, c, core); err != nil {
			return nil, err
		}
	}
	return c, w.module.publishFieldChanges(ctx, s, c, fieldsBefore)
}

// followDestinations carries the Unsubscribes of the email and the phone that after replaced to the
// ones it holds now, in the transaction of the write (ADR 0265), and records what it carried, one
// contact.opt_outs_carried per Channel. The email's Confirmation follows after them (ADR 0274); a
// phone's does not. A key filled or cleared, or kept, carries nothing: there is
// no old destination to follow or no new one to carry to.
func (m *Module) followDestinations(ctx context.Context, s *scoped.Scoped, before, after *ent.Contact) error {
	email := func(a *emailaddress.Address) *string {
		if a == nil {
			return nil
		}
		return new(a.String())
	}
	for _, key := range []struct {
		channel  channels.Channel
		from, to *string
	}{
		{channels.Email, email(before.Email), email(after.Email)},
		{channels.SMS, before.Phone, after.Phone},
		{channels.WhatsApp, before.Phone, after.Phone},
	} {
		if key.from == nil || key.to == nil || *key.from == *key.to {
			continue
		}
		carried, err := m.optOuts.Follow(ctx, s, unsubscribes.FollowInput{
			Channel: key.channel, From: *key.from, To: *key.to, ContactID: after.ID, At: m.now(),
		})
		if err != nil {
			return fmt.Errorf("carry the %s's unsubscribes: %w", key.channel, err)
		}
		switch key.channel {
		case channels.Email:
			// After the Unsubscribes, so an opt-out of everything carried means no Confirmation (ADR 0274).
			if _, err := m.confirmations.Carry(ctx, s, confirmations.CarryInput{From: *key.from, To: *key.to, ContactID: after.ID, At: m.now()}); err != nil {
				return err
			}
		case channels.SMS, channels.WhatsApp, channels.Telegram:
			// A phone's Confirmation is not carried: the number needs its own (ADR 0274).
		}
		if len(carried) == 0 {
			continue
		}
		// It is not an unsubscribe: the person stopped nothing today (ADR 0265).
		sources := lo.Map(carried, func(src sendingsource.Source, _ int) contactevents.CarriedSource {
			automationID, _ := src.AutomationID()
			topicID, _ := src.TopicID()
			return contactevents.CarriedSource{Kind: src.Kind(), AutomationID: automationID, TopicID: topicID}
		})
		carriedEvent := (&contactevents.OptOutsCarried{
			WorkspaceID: s.WorkspaceID(), ContactID: after.ID, Sources: sources, Via: contactevents.CarriedByAddressChange, ObservedAt: m.now(),
		}).On(key.channel, *key.to)
		if err := m.bus.PublishIn(ctx, s, carriedEvent); err != nil {
			return err
		}
	}
	return nil
}

// withGuesses is the Core with the browser's guesses taking a time zone or locale the Core leaves
// and the Contact (its stored values given) has none of.
func (in UpsertInput) withGuesses(timeZone, locale *string) Core {
	c := in.Core
	if c.TimeZone.IsKeep() && timeZone == nil && in.GuessedTimeZone != nil {
		c.TimeZone = patch.Set(*in.GuessedTimeZone)
	}
	if c.Locale.IsKeep() && locale == nil && in.GuessedLocale != nil {
		c.Locale = patch.Set(*in.GuessedLocale)
	}
	return c
}

// applyCore writes a Core patch onto an update of a Contact.
func applyCore(q *scoped.ContactScopedUpdateOne, c Core) {
	c.FirstName.Apply(q.SetFirstName, q.ClearFirstName)
	c.LastName.Apply(q.SetLastName, q.ClearLastName)
	c.TimeZone.Apply(q.SetTimeZone, q.ClearTimeZone)
	c.Country.Apply(q.SetCountry, q.ClearCountry)
	c.Locale.Apply(q.SetLocale, q.ClearLocale)
	c.City.Apply(q.SetCity, q.ClearCity)
	c.Avatar.Apply(q.SetAvatar, q.ClearAvatar)
	c.Birthday.Apply(q.SetBirthday, q.ClearBirthday)
}

// createCore sets the attributes a Core patch sets on a new Contact; a clear of one it never had
// is nothing.
func createCore(q *scoped.ContactScopedCreate, c Core) {
	c.FirstName.ApplySet(q.SetFirstName)
	c.LastName.ApplySet(q.SetLastName)
	c.TimeZone.ApplySet(q.SetTimeZone)
	c.Country.ApplySet(q.SetCountry)
	c.Locale.ApplySet(q.SetLocale)
	c.City.ApplySet(q.SetCity)
	c.Avatar.ApplySet(q.SetAvatar)
	c.Birthday.ApplySet(q.SetBirthday)
}

// enrich fills the Contact's missing alias keys, writes the core attributes in gives and merges
// the typed Custom fields into its own, recording each field it changes when the write records them.
// The Contact is read again under the lock the update takes anyway, so two Identifies of one
// Contact merge, and record, one after the other. An enrichment that changes nothing writes
// nothing: the Contact keeps its revision and updated_at, so an editor open on it can still save
// (ADR 0119), and a tracker that identifies on every page view does not rewrite the row.
//
// A vouched write retries without each email or phone another Contact holds, whether it
// would fill a missing key or replace one. The unique constraint decides under contention (ADR 0265).
//
// The Result says what the write did to the Contact found under the lock (enriched).
func (w contactWrite) enrich(ctx context.Context, s *scoped.Scoped, id int64, in UpsertInput, typed map[string]any) (Result, error) {
	locked, err := w.module.locks.Lock(ctx, s, id)
	if err != nil {
		return Result{}, err
	}
	var left keysLeftOut
	existing := locked.Contact()
	if err := in.checkUserTarget(existing); err != nil {
		return Result{}, err
	}
	if in.Claimed {
		in, typed = in.claimedOver(existing), fillOnlyFields(typed, existing.CustomFields)
	}
	for {
		core := in.withGuesses(existing.TimeZone, existing.Locale)
		email, said := in.emailOver(existing)
		verified, err := w.module.verification(existing, email, emailOf(in.Email), heard(w.origin, email, said))
		if err != nil {
			return Result{}, err
		}
		if !enriches(existing, in, core, typed) && optional.Equal(VerificationOf(existing), verified) {
			return enriched(existing, existing, left), nil
		}
		q := s.Contact().UpdateOneID(existing.ID)
		if existing.SubjectID == nil {
			optional.Set(in.SubjectID, q.SetSubjectID)
		}
		if existing.UserID == nil && in.userID != 0 {
			q.SetUserID(in.userID)
		}
		if existing.Email == nil || in.replaces(existing) {
			optional.Set(emailOf(in.Email), q.SetEmail)
		}
		if existing.Phone == nil || in.replaces(existing) {
			optional.Set(in.Phone, q.SetPhone)
		}
		WriteVerification(q, existing, verified)
		applyCore(q, core)
		if len(typed) > 0 {
			q.SetCustomFields(lo.Assign(existing.CustomFields, typed))
		}
		c, err := w.save(ctx, s, existing, q.Save, in.Core)
		switch {
		case in.VouchedKeys && in.Email != nil && errors.Is(err, ErrEmailTaken):
			in, left.email = in.withoutEmail(), true
		case in.VouchedKeys && in.Phone != nil && errors.Is(err, ErrPhoneTaken):
			in.Phone, left.phone = nil, true
		case err != nil:
			return Result{}, err
		default:
			return enriched(existing, c, left), nil
		}
	}
}

// enriched is the Result of an enrichment that turned before, as the lock read it, into after: a
// Contact read before the lock may have been written since.
func enriched(before, after *ent.Contact, left keysLeftOut) Result {
	res := Result{Contact: after, leftOut: left, emailNotVerified: leavesUnverified(before, after)}
	if before.Phone != nil && after.Phone != nil && *before.Phone != *after.Phone {
		res.replacedPhone = *before.Phone
	}
	return res
}

// replaces reports whether the write replaces the email and phone of existing instead of filling
// them: it is vouched for and existing holds the SubjectID it sends (ADR 0265), or refers to the
// User it is of.
func (in UpsertInput) replaces(existing *ent.Contact) bool {
	sameSubject := in.SubjectID != nil && existing.SubjectID != nil && *in.SubjectID == *existing.SubjectID
	return in.VouchedKeys && (sameSubject || in.refersTo(existing))
}

// replacedKeys reports which of the email and the phone the write replaces with another value: it
// replaces (replaces) a key existing holds.
func (in UpsertInput) replacedKeys(existing *ent.Contact) (email, phone bool) {
	if !in.replaces(existing) {
		return false, false
	}
	address := emailOf(in.Email)
	email = address != nil && existing.Email != nil && address.String() != existing.Email.String()
	phone = in.Phone != nil && existing.Phone != nil && *in.Phone != *existing.Phone
	return email, phone
}

// claimedOver is a claimed assertion as it may touch existing (ADR 0171): no alias key, since one
// would hand the Contact's mail or messages to whoever claimed it, and only the core attributes
// existing has no value of.
func (in UpsertInput) claimedOver(existing *ent.Contact) UpsertInput {
	in = in.withoutEmail()
	in.SubjectID, in.Phone = nil, nil
	in.Core = Core{
		FirstName: fillOnly(in.FirstName, existing.FirstName),
		LastName:  fillOnly(in.LastName, existing.LastName),
		TimeZone:  fillOnly(in.TimeZone, existing.TimeZone),
		Country:   fillOnly(in.Country, existing.Country),
		Locale:    fillOnly(in.Locale, existing.Locale),
		City:      fillOnly(in.City, existing.City),
		Avatar:    fillOnly(in.Avatar, existing.Avatar),
		Birthday:  fillOnly(in.Birthday, existing.Birthday),
	}
	return in
}

// fillOnly is f where the Contact has no value of the attribute, and a keep where it has one or f
// would clear it.
func fillOnly[T any](f patch.Field[T], have *T) patch.Field[T] {
	if have != nil || f.IsClear() {
		return patch.Keep[T]()
	}
	return f
}

// fillOnlyFields is the Custom fields of typed that stored holds no value of.
func fillOnlyFields(typed, stored map[string]any) map[string]any {
	return lo.PickBy(typed, func(key string, _ any) bool { return stored[key] == nil })
}

// enriches reports whether enrich writes anything into existing: an alias key it lacks, a core
// attribute core sets to another value or clears, or a Custom field typed holds another value of.
// The Custom fields are the change set publishFieldChanges records (changedFields), not a second
// comparison of them.
func enriches(existing *ent.Contact, in UpsertInput, core Core, typed map[string]any) bool {
	fills := func(have, given *string) bool { return have == nil && given != nil }
	if existing.UserID == nil && in.userID != 0 {
		return true
	}
	if fills(existing.SubjectID, in.SubjectID) || (existing.Email == nil && in.Email != nil) || fills(existing.Phone, in.Phone) {
		return true
	}
	if email, phone := in.replacedKeys(existing); email || phone {
		return true
	}
	same := func(a, b string) bool { return a == b }
	if differs(core.FirstName, existing.FirstName, same) || differs(core.LastName, existing.LastName, same) ||
		differs(core.TimeZone, existing.TimeZone, same) || differs(core.Country, existing.Country, same) ||
		differs(core.Locale, existing.Locale, same) || differs(core.City, existing.City, same) ||
		differs(core.Avatar, existing.Avatar, same) || differs(core.Birthday, existing.Birthday, time.Time.Equal) {
		return true
	}
	return len(changedFields(existing.CustomFields, lo.Assign(existing.CustomFields, typed))) > 0
}

// differs reports whether f laid over have leaves another value than have.
func differs[T any](f patch.Field[T], have *T, eq func(a, b T) bool) bool {
	return !optional.EqualFunc(f.Over(have), have, eq)
}

// AliasKeys are the alias keys a Contact is resolved by; a nil key is not asserted.
type AliasKeys struct {
	SubjectID, Email, Phone *string
}

// AgreeWith reports whether each key k asserts is the same key as proven's, read as Resolve matches
// them: the subject_id trimmed, the email in its Email case and the phone as an international
// number (E.164), so "+1 (415) 555-0810" and "+14155550810" agree. A key k does not assert (nil or
// blank) agrees with anything; one asserted where proven has none, or a phone that is no number
// beside one that is, does not.
func (k AliasKeys) AgreeWith(proven AliasKeys) bool {
	sent, have := k.keyed(), proven.keyed()
	return agrees(sent.SubjectID, have.SubjectID) && agrees(sent.Email, have.Email) && agrees(sent.Phone, have.Phone)
}

// normalized is k with each key trimmed, a blank one nil, and the email in its Email case.
func (k AliasKeys) normalized() AliasKeys {
	k.SubjectID, k.Email, k.Phone = trimmed(k.SubjectID), trimmed(k.Email), trimmed(k.Phone)
	if k.Email != nil {
		k.Email = new(canonicalEmail(*k.Email))
	}
	return k
}

// keyed is k as its keys are matched (normalized), a phone in E.164 where it is a number and kept
// as trimmed where it is none, so a phone that is no number is still a key asserted.
func (k AliasKeys) keyed() AliasKeys {
	k = k.normalized()
	if p, err := e164(k.Phone, nil); err == nil && p != nil {
		k.Phone = p
	}
	return k
}

// agrees reports whether a key sent agrees with the one held: one not sent always does.
func agrees(sent, held *string) bool {
	return sent == nil || held != nil && *sent == *held
}

// Resolve finds an existing Contact by any present alias key (subject_id → email →
// phone), or returns nil. It never creates. Keys are matched as normalized (AliasKeys.normalized),
// so callers may pass raw values: a phone is read as an international number, and one that is none
// (a local number, garbage) resolves nothing.
func (m *Module) Resolve(ctx context.Context, s *scoped.Scoped, keys AliasKeys) (*ent.Contact, error) {
	return resolve(ctx, s, keys)
}

func resolve(ctx context.Context, s *scoped.Scoped, by AliasKeys) (*ent.Contact, error) {
	rows, a, err := matches(ctx, s, by)
	if err != nil {
		return nil, err
	}
	return ranked(rows, a), nil
}

// matches are the Contacts any of the keys names, and the keys as normalized to match them: a
// phone is read as an international number, and one that is none resolves nothing.
func matches(ctx context.Context, s *scoped.Scoped, by AliasKeys) ([]*ent.Contact, AliasKeys, error) {
	keys, a := aliasKeys(by)
	if len(keys) == 0 {
		return nil, a, nil
	}
	// One query for all the keys: each is unique in the Workspace, so it matches a row at most.
	rows, err := s.Contact().Query().Where(contact.Or(keys...)).All(ctx)
	return rows, a, err
}

// aliasKeys are the predicates of the keys by gives, and the keys as normalized to match them.
func aliasKeys(by AliasKeys) ([]predicate.Contact, AliasKeys) {
	a := by.normalized()
	if a.Phone != nil {
		if p, err := e164(a.Phone, nil); err == nil {
			a.Phone = p
		} else {
			a.Phone = nil
		}
	}
	var keys []predicate.Contact
	if a.SubjectID != nil {
		keys = append(keys, contact.SubjectID(*a.SubjectID))
	}
	if a.Email != nil {
		if address := emailOf(a.Email); address != nil {
			keys = append(keys, contact.Email(*address))
		}
	}
	if a.Phone != nil {
		keys = append(keys, contact.Phone(*a.Phone))
	}
	return keys, a
}

// ranked is the Contact of rows the keys' rank picks: the one of the subject_id, then the email,
// then the phone. nil when rows is empty.
func ranked(rows []*ent.Contact, a AliasKeys) *ent.Contact {
	rank := func(c *ent.Contact) int {
		switch {
		case a.SubjectID != nil && lo.FromPtr(c.SubjectID) == *a.SubjectID:
			return 0
		case a.Email != nil && lo.FromPtr(c.Email).String() == *a.Email:
			return 1
		default:
			return 2
		}
	}
	return lo.MinBy(rows, func(x, y *ent.Contact) bool { return rank(x) < rank(y) })
}

// withReadablePhone is in with its phone in E.164, so that rankedKeys knows the number another
// Contact holds however the row writes it. A phone that cannot be read (upsertedPhone) is left out
// of a row that another alias key names, as a CSV import leaves out such a cell; it stays, to be
// refused, where it is the only key.
func withReadablePhone(ctx context.Context, s *scoped.Scoped, in UpsertInput) (UpsertInput, error) {
	p, err := upsertedPhone(ctx, s, in)
	switch {
	case err == nil:
		in.Phone = p
	case !validation.IsRefusal(err):
		return in, err
	case in.SubjectID != nil || in.Email != nil:
		in.Phone = nil
	}
	return in, nil
}

// rankedKeys is in without the alias keys that name another Contact than the one the keys' rank
// picks, and whether it left any out (ADR 0138): the row is then written to that one Contact, with
// a warning, until ADR 0128 makes such a row a Duplicate candidate. A row whose keys name one
// Contact, or none, stays as it is.
func rankedKeys(ctx context.Context, s *scoped.Scoped, in UpsertInput) (UpsertInput, bool, error) {
	rows, a, err := matches(ctx, s, in.keys())
	if err != nil || len(rows) < 2 {
		return in, false, err
	}
	picked := ranked(rows, a)
	for _, other := range rows {
		if other.ID == picked.ID {
			continue
		}
		if a.SubjectID != nil && lo.FromPtr(other.SubjectID) == *a.SubjectID {
			in.SubjectID = nil
		}
		if a.Email != nil && lo.FromPtr(other.Email).String() == *a.Email {
			in = in.withoutEmail()
		}
		if a.Phone != nil && lo.FromPtr(other.Phone) == *a.Phone {
			in.Phone = nil
		}
	}
	return in, true, nil
}

// ResolveID resolves an existing Contact by any present alias key (subject_id
// → email → phone) and returns its id, or 0 if none matches. It never creates a
// Contact — used by event ingest to attach an event to a Contact by stable identity
// when one already exists, leaving it anonymous (0) otherwise. The Contact is referenced to the
// end of the transaction s is bound to (contactlock), so a fact that names it cannot outlive it.
func (m *Module) ResolveID(ctx context.Context, s *scoped.Scoped, by AliasKeys) (int64, error) {
	keys, a := aliasKeys(by)
	if len(keys) == 0 {
		return 0, nil
	}
	rows, err := m.locks.ReferenceAll(ctx, s, contact.Or(keys...))
	if err != nil {
		return 0, err
	}
	if c := ranked(rows, a); c != nil {
		return c.ID, nil
	}
	return 0, nil
}

// ReferenceID returns a known Contact ID under the reference lock, or zero after erasure.
func (m *Module) ReferenceID(ctx context.Context, s *scoped.Scoped, id int64) (int64, error) {
	return m.locks.Referenced(ctx, s, id)
}

func (m *Module) publishCreated(ctx context.Context, s *scoped.Scoped, c *ent.Contact) error {
	return m.bus.PublishIn(ctx, s, &contactevents.ContactCreated{WorkspaceID: s.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(), CreatedVia: string(c.CreatedVia)})
}

// normalized trims the alias keys and lowercases the email; one set blank keeps the stored value.
func (in UpdateInput) normalized() UpdateInput {
	in.SubjectID = trimmedPatch(in.SubjectID)
	in.Phone = trimmedPatch(in.Phone)
	in.Email = trimmedPatch(in.Email).Map(canonicalEmail)
	in.Core = in.Core.normalized()
	return in
}

// keys are the alias keys in asserts.
func (in UpsertInput) keys() AliasKeys {
	return AliasKeys{SubjectID: in.SubjectID, Email: in.Email, Phone: in.Phone}
}

func (in UpsertInput) normalized() UpsertInput {
	keys := in.keys().normalized()
	in.SubjectID, in.Email, in.Phone = keys.SubjectID, keys.Email, keys.Phone
	in.Core = in.Core.normalized()
	in.GuessedTimeZone = guess(in.GuessedTimeZone, timeZoneName)
	in.GuessedLocale = guess(in.GuessedLocale, localeTag)
	return in
}

func trimmedPatch(f patch.Field[string]) patch.Field[string] {
	v, ok := f.Get()
	if !ok {
		return f
	}
	t := trimmed(&v)
	if t == nil {
		return patch.Keep[string]()
	}
	return patch.Set(*t)
}

func (a Attributes) normalized() Attributes {
	keys := AliasKeys{SubjectID: a.SubjectID, Email: a.Email, Phone: a.Phone}.normalized()
	a.SubjectID, a.Email, a.Phone = keys.SubjectID, keys.Email, keys.Phone
	if a.Country != nil {
		a.Country = new(canonicalCountry(*a.Country))
	}
	if a.Locale != nil {
		a.Locale = new(canonicalLocale(*a.Locale))
	}
	return a
}

func trimmed(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}

// Get returns the Contact with its Tags loaded, sorted by name, or ErrNotFound.
func (m *Module) Get(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Contact, error) {
	c, err := s.Contact().Query().Where(contact.ID(id)).
		WithTags(func(q *ent.TagQuery) { q.Order(ent.Asc(tag.FieldName)) }).
		WithSources().
		Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	return c, nil
}

// Exists reports whether the Contact Get would return is there, without reading it.
func (m *Module) Exists(ctx context.Context, s *scoped.Scoped, id int64) (bool, error) {
	return s.Contact().Query().Where(contact.ID(id)).Exist(ctx)
}

// Filter narrows a list of Contacts; the zero value keeps them all.
type Filter struct {
	// Search keeps the Contacts whose address, first name or last name contains it, ignoring case.
	Search string `json:"search,omitempty"`
	// Tags keeps the Contacts that carry any of the Tags of these exact names.
	Tags []string `json:"tags,omitempty"`
	// Countries keeps the Contacts in any of these ISO 3166-1 alpha-2 countries.
	Countries []string `json:"countries,omitempty"`
	// Channel is the Channel States are asked on, empty for any Channel. Without States it narrows
	// nothing.
	Channel channels.Channel `json:"channel,omitempty"`
	// States keeps the Contacts whose Channel state is one of these (ADR 0213): the state on Channel,
	// or without one the state on at least one Channel. StateNone on any Channel would keep nearly
	// everyone, so without a Channel it keeps a Contact with no Destination on any. No States keep
	// every Contact.
	States []eligibility.State `json:"states,omitempty"`
	// LeftTopicIDs keeps the Contacts whose email address has left one of the Topics (ADR 0276),
	// exactly it: an opt-out of another Topic, of an Automation or of everything keeps nobody. No
	// Topics keeps every Contact.
	LeftTopicIDs []int64 `json:"leftTopicIds,omitempty"`
	// CreatedAfter and UpdatedAfter keep the Contacts created, and last changed, at that moment or
	// later. A zero one keeps every Contact.
	CreatedAfter time.Time `json:"createdAfter,omitzero"`
	UpdatedAfter time.Time `json:"updatedAfter,omitzero"`
}

// Where is the filter as the predicates a Contact query takes: the one compile of the Contacts
// list's filter, which the list and the CSV export of the filtered list both read, so the file
// holds the Contacts the list shows. The Channel states compile as a Segment's channelState leaf
// does (eligibility.StateIn).
func (f Filter) Where() []predicate.Contact {
	var out []predicate.Contact
	if f.Search != "" {
		out = append(out, contact.Or(
			predicate.Contact(sql.FieldContainsFold(contact.FieldEmail, f.Search)),
			contact.FirstNameContainsFold(f.Search),
			contact.LastNameContainsFold(f.Search),
		))
	}
	if len(f.Tags) > 0 {
		keys := lo.Map(f.Tags, func(name string, _ int) string { return tagname.Key(name) })
		out = append(out, contact.HasTagsWith(tag.NameKeyIn(keys...)))
	}
	if len(f.Countries) > 0 {
		out = append(out, contact.CountryIn(f.Countries...))
	}
	if len(f.LeftTopicIDs) > 0 {
		out = append(out, contact.Or(lo.Map(f.LeftTopicIDs, func(id int64, _ int) predicate.Contact {
			return eligibility.EmailOptedOutOf(sendingsource.Topic(id))
		})...))
	}
	if !f.CreatedAfter.IsZero() {
		out = append(out, contact.CreatedAtGTE(f.CreatedAfter))
	}
	if !f.UpdatedAfter.IsZero() {
		out = append(out, contact.UpdatedAtGTE(f.UpdatedAfter))
	}
	// No states is no narrowing: StateIn of none keeps nobody.
	if len(f.States) > 0 {
		out = append(out, f.inStates())
	}
	return out
}

// inStates is the filter's States on its Channel, or on any Channel, as one predicate.
func (f Filter) inStates() predicate.Contact {
	if f.Channel != "" {
		return eligibility.StateIn(f.Channel, f.States...)
	}
	onEach := func(states ...eligibility.State) []predicate.Contact {
		return lo.Map(channels.All(), func(ch channels.Channel, _ int) predicate.Contact { return eligibility.StateIn(ch, states...) })
	}
	var kept []predicate.Contact
	if standing := lo.Without(f.States, eligibility.StateNone); len(standing) > 0 {
		kept = onEach(standing...)
	}
	if lo.Contains(f.States, eligibility.StateNone) {
		kept = append(kept, contact.And(onEach(eligibility.StateNone)...))
	}
	return contact.Or(kept...)
}

// Query is the Workspace's Contacts narrowed by f, with their Tags, ascending by id: the one list /api
// reads, and the one of a Segment's members (ADR 0342).
func (f Filter) Query(s *scoped.Scoped) *ent.ContactQuery {
	return f.query(s, ListOrder{})
}

// query is Query in the order o.
func (f Filter) query(s *scoped.Scoped, o ListOrder) *ent.ContactQuery {
	return s.Contact().Query().
		WithTags(func(q *ent.TagQuery) { q.Order(ent.Asc(tag.FieldName)) }).
		WithSources().
		Where(f.Where()...).
		Order(o.terms()...)
}

// Sort is what the frontend's Contacts list is ordered by.
type Sort string

const (
	// SortCreatedAt orders by when the Contact was created.
	SortCreatedAt Sort = "createdAt"
	// SortEmail orders by email address.
	SortEmail Sort = "email"
)

// ListOrder is the order of the frontend's Contacts list; the zero value is ascending by id (ADR 0342).
type ListOrder struct {
	// Sort is what the list is ordered by; empty is the id.
	Sort Sort
	// Direction of the order; empty is ascending by id and by email, the newest first by a time.
	Direction pagination.Direction
}

// terms is the ORDER BY of the order. The id breaks every tie in the same direction, so a page is
// stable, and each order is one an index of the Contacts reads (ent/schema/contact.go). A Contact
// without an email comes last by email, in both directions.
func (o ListOrder) terms() []contact.OrderOption {
	dir := o.Direction
	if dir == "" {
		dir = pagination.Asc
		if o.Sort == SortCreatedAt {
			dir = pagination.Desc
		}
	}
	term := sql.OrderAsc()
	if dir == pagination.Desc {
		term = sql.OrderDesc()
	}
	switch o.Sort {
	case SortCreatedAt:
		return []contact.OrderOption{contact.ByCreatedAt(term), contact.ByID(term)}
	case SortEmail:
		return []contact.OrderOption{contact.ByEmail(term, sql.OrderNullsLast()), contact.ByID(term)}
	}
	return []contact.OrderOption{contact.ByID(term)}
}

// Listed is a Contact as the frontend's list shows it: with its State on each Channel (ADR 0213).
type Listed struct {
	Contact                                            *ent.Contact
	EmailState, SMSState, TelegramState, WhatsappState eligibility.State
}

// ListInput narrows and orders the frontend's Contacts list.
type ListInput struct {
	Filter Filter
	Order  ListOrder
}

// ListWithStates returns one page of the Workspace's Contacts that in keeps, in its order, each with
// its Channel states, read for the whole page at once.
func (m *Module) ListWithStates(ctx context.Context, s *scoped.Scoped, p pagination.Params, in ListInput) (pagination.Page[Listed], error) {
	page, err := pagination.List(ctx, p, in.Filter.query(s, in.Order))
	if err != nil {
		return pagination.Page[Listed]{}, err
	}
	states, err := m.states.States(ctx, s, page.Items)
	if err != nil {
		return pagination.Page[Listed]{}, err
	}
	return page.Map(func(c *ent.Contact) Listed {
		st := states[c.ID]
		return Listed{Contact: c, EmailState: st[channels.Email], SMSState: st[channels.SMS], TelegramState: st[channels.Telegram], WhatsappState: st[channels.WhatsApp]}
	}), nil
}

// canonicalEmail is raw in its Email case when it is an address (ADR 0244), so either form of one
// matches its Contact. A string that is no address is only trimmed and lower-cased: checked refuses
// it where it is written.
func canonicalEmail(raw string) string {
	if address, err := emailaddress.Parse(raw); err == nil {
		return address.String()
	}
	return strings.ToLower(strings.TrimSpace(raw))
}

// emailOf is the address an ent field holds for email, parsed; nil when email is nil or no address,
// which checked has already refused where a Contact is written.
func emailOf(email *string) *emailaddress.Address {
	if email == nil {
		return nil
	}
	address, err := emailaddress.Parse(*email)
	if err != nil {
		return nil
	}
	return &address
}

// emailPatch is the patch of an address as the ent field holds it.
func emailPatch(f patch.Field[string]) patch.Field[emailaddress.Address] {
	return patch.Of(lo.FromPtr(emailOf(f.Ptr())), f.Changes(), f.IsClear())
}
