package contacts

import (
	"context"
	"log/slog"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/addresscheck"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/contactbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// IntakeInput is one row of a Contact intake (GLOSSARY, ADR 0022): the Contact it asserts, the Tags
// it adds and the email, SMS and Engagement tracking consent it carries.
type IntakeInput struct {
	UpsertInput

	// Tags are the names of Tags the row adds to the Contact, each created on first use (ADR 0138).
	// A Tag the Contact has stays, and none is removed.
	Tags []string

	// EmailConsent is the evidence of email consent the Contact's address gave outside sphericon
	// (an import's consent columns): the row records an imported email Confirmation for the
	// address in the same transaction (ADR 0138). nil records none.
	EmailConsent *confirmations.Evidence

	// SMSConsent is the evidence of SMS consent the Contact's phone gave outside sphericon (an
	// import's consent columns): the row records an imported SMS Confirmation for the phone in
	// the same transaction (ADR 0077). nil records none.
	SMSConsent *confirmations.Evidence

	// WhatsAppConsent is SMSConsent's twin on WhatsApp: the row records an imported WhatsApp
	// Confirmation for the phone. nil records none.
	WhatsAppConsent *confirmations.Evidence

	// EngagementTracking is the Engagement tracking consent the Contact's Destinations gave
	// outside sphericon (ADR 0120): the row records it as imported in the same transaction.
	EngagementTracking engagementtracking.ContactObservations
}

// Warning is a trait of an intake row worth the importer's attention; its Contact is stored all the
// same. The values are the contract's ContactBatchWarning.
type Warning string

const (
	// WarningDisposableEmail: the row's address is at a throwaway mailbox provider (ADR 0117).
	WarningDisposableEmail Warning = "disposable_email"
	// WarningRoleEmail: the row's address is a function's rather than a person's (ADR 0117).
	WarningRoleEmail Warning = "role_email"
	// WarningEmailTypo: the row's address looks like a typo of a big mailbox domain; the address
	// is stored as given and the suggestion goes beside the warning (ADR 0238).
	WarningEmailTypo Warning = "email_typo"
	// WarningConsentTimeInFuture: a consent of the row stated a time after now, which was dropped
	// and the consent recorded as given now (ADR 0138).
	WarningConsentTimeInFuture Warning = "consent_time_in_future"
	// WarningKeysNameTwoContacts: the row's alias keys named two Contacts, and it was written to the
	// one their rank picks without the keys of the other (ADR 0138). A CSV import's rows carry it
	// (Import), as does a vouched write that would fill or replace an email or phone with
	// one another Contact holds (ADR 0265).
	WarningKeysNameTwoContacts Warning = "keys_name_two_contacts"
	// WarningPhoneConsentNotCarried: the write replaced a phone that had a Confirmation and the new
	// phone has none once the write is done, consent sent with it included (ADR 0274). Consent to
	// texts is for a number, so the texts to this Contact stop until the new number has its own.
	WarningPhoneConsentNotCarried Warning = "phone_consent_not_carried"
	// WarningEmailNotVerified: the write gave the Contact an email address it did not have, and left
	// it not verified (ADR 0428). It says so whether or not the Workspace asks for a Verified address:
	// turning the switch on later verifies nobody.
	WarningEmailNotVerified Warning = "email_not_verified"
)

// intakeMode is how a Contact intake writes its rows: onlyNew leaves a Contact the Workspace has as
// it is but for its refusals, rankKeys writes a row whose keys name two Contacts to the one their
// rank picks (the CSV import's, ADR 0138).
type intakeMode struct {
	onlyNew, rankKeys bool
}

// Intake validates, previews and writes batches of Contact rows and their consent.
type Intake struct {
	people   *Module
	tracking *engagementtracking.Module
}

// NewIntake builds the batch intake over the Contacts and their Engagement tracking consent.
func NewIntake(people *Module, tracking *engagementtracking.Module) *Intake {
	return &Intake{people: people, tracking: tracking}
}

// UpsertBatch is the Contact intake of the API's batch upsert: it upserts each item in its own
// transaction, in order, so a failing item neither rolls back nor blocks the others; it stops before
// ctx's time is up, the items left batch.ErrNotProcessed; each new
// Contact publishes contact.created with its own commit, and a row's Tags and consent are written
// in the row's transaction. The outcomes are in the order of items: the Contact's Result, or the
// domain or storage error of its row (intake says what a row does and refuses).
//
// A batch is an import (ADR 0022): its rows are written through an unaudited scope and
// the whole batch is recorded as ONE contact.import entry (counts only), not one entry
// per row. It brings earlier state rather than something happening now, so it records no
// contact.field_changed (#897). The rows commit one by one (a failing row must not poison the others), so
// the entry cannot share their transaction: if recording it fails the failure is
// logged and the committed outcomes are still returned, never a 500 for an import
// that happened. A batch of fewer or more items than the contract's ContactBatch is refused whole,
// before any row.
func (m *Intake) UpsertBatch(ctx context.Context, s *scoped.Scoped, via createdvia.Via, items []IntakeInput) (batch.Result[Result], error) {
	out, err := m.rowsInTime(ctx, s, via, items)
	if err != nil {
		return batch.Result[Result]{}, err
	}
	m.recordBatch(ctx, s, out)
	return out, nil
}

// BackfillBatch is UpsertBatch for the Contacts of an earlier system (ADR 0044): every Event its rows
// publish is history, so it starts nothing. The batch's contact.import entry is what the token did
// now, not history, so it is recorded outside the cause and reaches the endpoints that opted into it.
func (m *Intake) BackfillBatch(ctx context.Context, s *scoped.Scoped, via createdvia.Via, items []IntakeInput) (batch.Result[Result], error) {
	out, err := m.rowsInTime(events.WithCause(ctx, events.Backfill()), s, via, items)
	if err != nil {
		return batch.Result[Result]{}, err
	}
	m.recordBatch(ctx, s, out)
	return out, nil
}

// rowsInTime is rows for a batch a client waits for: the rows there is time for (batch.InTime).
func (m *Intake) rowsInTime(ctx context.Context, s *scoped.Scoped, via createdvia.Via, items []IntakeInput) (batch.Result[Result], error) {
	ctx, cancel := batch.Deadline(ctx)
	defer cancel()
	return m.rows(ctx, s, via, items, intakeMode{}, batch.InTime)
}

// recordBatch records the one contact.import entry of a batch whose rows are committed, whatever
// became of ctx; a failure is logged, since the import happened.
func (m *Intake) recordBatch(ctx context.Context, s *scoped.Scoped, out batch.Result[Result]) {
	var sum importSummary
	for _, o := range out.Items {
		switch {
		case o.Err != nil:
			sum.Failed++
		case o.Value.Created:
			sum.Created++
		default:
			sum.Updated++
		}
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), batch.RecordTimeout)
	defer cancel()
	if err := m.people.recordImport(ctx, s, sum); err != nil {
		slog.ErrorContext(ctx, "record contact.import audit entry", "workspace_id", s.WorkspaceID(), "error", err)
	}
}

// ImportInput is one batch of a CSV import's job (ADR 0138): its rows, typed already, the job's
// cause and the "only add new Contacts" choice.
type ImportInput struct {
	Rows []IntakeInput
	// Cause names the job on every Event the rows publish: events.Import, history that starts
	// nothing, or events.ImportAsNew when its Member chose to treat them as new sign-ups.
	Cause events.Cause
	// OnlyAddNew leaves a Contact the Workspace has as it is but for the refusals its row carries,
	// which narrow consent and are always recorded (Result.Kept).
	OnlyAddNew bool
}

// Import is the Contact intake's entry for a CSV import's job (ADR 0138): the rows of
// UpsertBatch, written through the scope s, which acts as the Member who ran the import, under the
// job's cause, with no Audit entry of its own: the job records one contact.import for the whole
// import. A Contact it creates is created via `import`. A row whose keys name two Contacts is
// written to the one their rank picks, with WarningKeysNameTwoContacts. A phone that cannot be read,
// such as one without a country code where no country is known, is left out of a row that has
// another key.
func (m *Intake) Import(ctx context.Context, s *scoped.Scoped, in ImportInput) (batch.Result[Result], error) {
	each := func(ctx context.Context, rows []IntakeInput, do func(context.Context, IntakeInput) (Result, error)) batch.Result[Result] {
		return batch.Each(rows, func(row IntakeInput) (Result, error) { return do(ctx, row) })
	}
	return m.rows(events.WithCause(ctx, in.Cause), s, createdvia.Import, in.Rows, intakeMode{onlyNew: in.OnlyAddNew, rankKeys: true}, each)
}

// eachRow runs an intake's write for every row: batch.InTime for a client that waits, every row for
// a job.
type eachRow func(context.Context, []IntakeInput, func(context.Context, IntakeInput) (Result, error)) batch.Result[Result]

// rows writes each item through an unaudited scope, in order, each in a transaction of its own
// (intake), after reading the mail verdicts of their domains once.
func (m *Intake) rows(ctx context.Context, s *scoped.Scoped, via createdvia.Via, items []IntakeInput, mode intakeMode, each eachRow) (batch.Result[Result], error) {
	if err := validation.Items(fieldname.Contacts, len(items), contactbounds.BatchMinItems, contactbounds.BatchMaxItems); err != nil {
		return batch.Result[Result]{}, err
	}
	rows := events.Unaudited(s)
	mail := m.mailVerdicts(ctx, items)
	return each(ctx, items, func(ctx context.Context, in IntakeInput) (Result, error) {
		return m.intake(ctx, rows, via, in, mail, mode)
	}), nil
}

// mailVerdicts reads whether the domain of each address the batch asserts accepts mail, one
// lookup per domain.
func (m *Intake) mailVerdicts(ctx context.Context, items []IntakeInput) map[string]addresscheck.Verdict {
	domains := lo.Uniq(lo.FilterMap(items, func(in IntakeInput, _ int) (string, bool) {
		d := addresscheck.Domain(lo.FromPtr(in.Email))
		return d, d != ""
	}))
	return addresscheck.Domains(ctx, m.people.mail, domains)
}

// intake is one row in its own transaction: the address check, the type of each Custom field
// value the Workspace has a field of, the Contact, its Tags, then its email, SMS and Engagement
// tracking consent. Before any row it reads, once per domain and outside every transaction,
// whether the domains of the batch's addresses accept mail (ADR 0117): a row that brings an
// address new to the Workspace at a domain that cannot receive mail is refused
// (ErrEmailDomainNoMail), and a stored row's Result carries the traits of its address
// (AddressTraits), which is stored as given. A consent
// time after now is dropped and the row warned (WarningConsentTimeInFuture). With mode.onlyNew, a
// row that resolves to a Contact the Workspace has records only the refusals it carries.
func (m *Intake) intake(ctx context.Context, s *scoped.Scoped, via createdvia.Via, in IntakeInput, mail map[string]addresscheck.Verdict, mode intakeMode) (Result, error) {
	in, warnings := m.dated(in)
	in.UpsertInput = in.normalized()
	var res Result
	txCtx, cancel := batch.Commit(ctx)
	defer cancel()
	err := m.people.bus.WithinScopedTx(txCtx, s, func(ts *scoped.Scoped) error {
		var err error
		res, err = m.intakeIn(ctx, ts, via, in, mail, mode)
		return err
	})
	if err != nil {
		return Result{}, err
	}
	if in.Email != nil {
		traits := addressTraits(*in.Email)
		res.Warnings = append(traits.Warnings, res.Warnings...)
		res.SuggestedEmail = traits.SuggestedEmail
	}
	res.Warnings = append(res.Warnings, warnings...)
	return res, nil
}

// PrepareBackfill checks addresses before the caller opens the transaction for a customer Import page.
// Its result joins that transaction so contacts and the corresponding checkpoint commit together.
func (m *Intake) PrepareBackfill(ctx context.Context, rows []IntakeInput) func(context.Context, *scoped.Scoped) batch.Result[Result] {
	mail := m.mailVerdicts(ctx, rows)
	return func(ctx context.Context, s *scoped.Scoped) batch.Result[Result] {
		ctx = events.WithCause(ctx, events.Backfill())
		s = events.Unaudited(s)
		return batch.Each(rows, func(in IntakeInput) (Result, error) {
			in.UpsertInput = in.normalized()
			var result Result
			err := s.Savepoint(ctx, func() error {
				var err error
				result, err = m.intakeIn(ctx, s, createdvia.DataSource, in, mail, intakeMode{rankKeys: true})
				return err
			})
			return result, err
		})
	}
}

func (m *Intake) intakeIn(ctx context.Context, ts *scoped.Scoped, via createdvia.Via, in IntakeInput, mail map[string]addresscheck.Verdict, mode intakeMode) (Result, error) {
	if err := admitAddress(ctx, ts, in.Email, mail); err != nil {
		return Result{}, err
	}
	res, err := m.people.importIn(ctx, ts, via, in.UpsertInput, mode)
	if err != nil {
		return Result{}, err
	}
	if res.Kept {
		in.EngagementTracking = engagementtracking.RefusalsOf(in.EngagementTracking)
		return res, m.recordTracking(ctx, ts, res, in)
	}
	if res.Created {
		ctx = events.OfNewContact(ctx)
	}
	if err := m.people.addTagsIn(ctx, ts, res.Contact, in.Tags); err != nil {
		return Result{}, err
	}
	row := in.withoutLeftOut(res.leftOut)
	if err := m.confirm(ctx, ts, res, row); err != nil {
		return Result{}, err
	}
	if err := m.recordTracking(ctx, ts, res, row); err != nil {
		return Result{}, err
	}
	if res.emailNotVerified {
		res.Warnings = append(res.Warnings, WarningEmailNotVerified)
	}
	err = m.people.warnPhoneConsent(ctx, ts, &res)
	return res, err
}

// dated is in with each consent time after now dropped, so the consent is recorded as given now
// (confirmations, ADR 0154), and the warning that says so.
func (m *Intake) dated(in IntakeInput) (IntakeInput, []Warning) {
	now := m.people.now()
	future := false
	for _, ev := range []**confirmations.Evidence{&in.EmailConsent, &in.SMSConsent, &in.WhatsAppConsent} {
		if *ev == nil || !(*ev).OccurredAt.After(now) {
			continue
		}
		undated := **ev
		undated.OccurredAt = time.Time{}
		*ev, future = &undated, true
	}
	if !future {
		return in, nil
	}
	return in, []Warning{WarningConsentTimeInFuture}
}

// addressTraits are what of address is worth the importer's attention: the flags of ADR 0117 and
// the likely typo of its domain (ADR 0238).
func addressTraits(address string) AddressTraits {
	traits := typoTraits(address)
	flags := lo.FilterMap(addresscheck.Flags(address), func(f addresscheck.Flag, _ int) (Warning, bool) {
		w, ok := flagWarnings[f]
		return w, ok
	})
	traits.Warnings = append(flags, traits.Warnings...)
	return traits
}

// typoTraits are the likely typo of the address's domain (ADR 0238), which needs no DNS: no
// traits when there is none.
func typoTraits(address string) AddressTraits {
	suggested := addresscheck.SuggestEmail(address)
	if suggested == "" {
		return AddressTraits{}
	}
	return AddressTraits{Warnings: []Warning{WarningEmailTypo}, SuggestedEmail: suggested}
}

// flagWarnings are the Warnings of the address check's flags.
var flagWarnings = map[addresscheck.Flag]Warning{
	addresscheck.Disposable: WarningDisposableEmail,
	addresscheck.Role:       WarningRoleEmail,
}

// admitAddress refuses an address new to the Workspace whose domain cannot receive mail (ADR
// 0117). An address a Contact already holds is past the check: the row sends again what the
// audience has, so the import stays repeatable whatever DNS answers now.
func admitAddress(ctx context.Context, s *scoped.Scoped, email *string, mail map[string]addresscheck.Verdict) error {
	if email == nil {
		return nil
	}
	address, err := emailaddress.Parse(*email)
	if err != nil {
		return nil //nolint:nilerr // checked refuses what is no address, where the row is written
	}
	if mail[addresscheck.Domain(address.String())] != addresscheck.NoMail {
		return nil
	}
	held, err := s.Contact().Query().Where(contact.EmailEQ(address)).Exist(ctx)
	if err != nil {
		return err
	}
	if held {
		return nil
	}
	return ErrEmailDomainNoMail
}

// withoutLeftOut is the row without the consent it carries for an email or a phone the write left
// out as another Contact's (ADR 0265): the evidence was collected for that destination, which the
// Contact does not hold, so it is recorded for none.
func (in IntakeInput) withoutLeftOut(left keysLeftOut) IntakeInput {
	if left.email {
		in.Email, in.EmailConsent, in.EngagementTracking.Email = nil, nil, nil
	}
	if left.phone {
		in.Phone, in.SMSConsent, in.EngagementTracking.SMS = nil, nil, nil
		in.WhatsAppConsent, in.EngagementTracking.WhatsApp = nil, nil
	}
	return in
}

// confirm records the email, SMS and WhatsApp consent a row carries (confirmations, ADR 0077, ADR 0138)
// for the address and the phone the row names, or the Contact's own when it names none: the
// evidence was collected for them. Consent for a Destination the Contact lacks is refused, so an
// import row never drops it silently.
func (m *Intake) confirm(ctx context.Context, s *scoped.Scoped, res Result, in IntakeInput) error {
	email, phone := consentDestinations(res, in)
	if ev := in.EmailConsent; ev != nil {
		err := m.people.confirmations.ImportIn(ctx, s, confirmations.ConfirmInput{
			Channel:     channels.Email,
			Destination: email,
			Evidence:    *ev,
		})
		if err != nil {
			return err
		}
	}
	for _, consent := range []struct {
		channel  channels.Channel
		evidence *confirmations.Evidence
	}{{channels.SMS, in.SMSConsent}, {channels.WhatsApp, in.WhatsAppConsent}} {
		if consent.evidence == nil {
			continue
		}
		err := m.people.confirmations.ImportIn(ctx, s, confirmations.ConfirmInput{
			Channel:     consent.channel,
			Destination: phone,
			Evidence:    *consent.evidence,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// recordTracking records the Engagement tracking consent a row carries for the Contact's email
// address and phone: the row's, else the ones the Contact has. Consent for a Destination the
// Contact lacks is refused. The consent was collected for the address and the number the row
// names, as SMS consent for its phone.
func (m *Intake) recordTracking(ctx context.Context, s *scoped.Scoped, res Result, in IntakeInput) error {
	email, phone := consentDestinations(res, in)
	return m.tracking.ImportIn(ctx, s, engagementtracking.ImportInput{
		Email:        email,
		Phone:        phone,
		Observations: in.EngagementTracking,
	})
}

// consentDestinations are the email address and the phone a row's consent was collected for: the
// row's, else the ones its Contact has ("" when neither has one).
func consentDestinations(res Result, in IntakeInput) (email, phone string) {
	email = lo.CoalesceOrEmpty(lo.FromPtr(in.Email), lo.FromPtr(res.Contact.Email).String())
	phone = lo.CoalesceOrEmpty(lo.FromPtr(res.Phone), lo.FromPtr(res.Contact.Phone))
	return email, phone
}

// AddressTraits are what of a row's email address the importer should see, as a stored row's
// Result carries them.
type AddressTraits struct {
	Warnings       []Warning
	SuggestedEmail string
}

// Verdicts judge rows as the intake would, writing nothing (a CSV import's preview, ADR 0138): an
// item's error is the intake's own refusal of its row (no alias key, an address that is none or
// whose domain cannot receive mail while no Contact holds it, ADR 0117, the domains read once, a
// phone that cannot be read, a Custom field value its field's type does not read), and the value
// of a row it would write the traits of its address. A refusal of a key another Contact holds is
// not judged: it needs the rows written before it. An error of a read ends the whole.
func (m *Intake) Verdicts(ctx context.Context, s *scoped.Scoped, rows []IntakeInput) (batch.Result[AddressTraits], error) {
	mail := m.mailVerdicts(ctx, rows)
	out := batch.Result[AddressTraits]{Items: make([]batch.Item[AddressTraits], len(rows))}
	for i := range rows {
		traits, err := verdict(ctx, s, &rows[i], mail)
		if _, refused := validation.Shown(err); err != nil && !refused {
			return batch.Result[AddressTraits]{}, err
		}
		out.Items[i] = batch.Item[AddressTraits]{Value: traits, Err: err}
	}
	return out, nil
}

// verdict is the traits of the row's address, or the intake's refusal of the row, or the error
// of a read.
func verdict(ctx context.Context, s *scoped.Scoped, row *IntakeInput, mail map[string]addresscheck.Verdict) (AddressTraits, error) {
	in, err := prepared(row.UpsertInput)
	if err != nil {
		return AddressTraits{}, err
	}
	email := in.Email
	if err := admitAddress(ctx, s, email, mail); err != nil {
		return AddressTraits{}, err
	}
	if _, err := upsertedPhone(ctx, s, in); err != nil {
		return AddressTraits{}, err
	}
	if err := checkFieldTypes(ctx, s, in.CustomFields); err != nil {
		return AddressTraits{}, err
	}
	if email == nil {
		return AddressTraits{}, nil
	}
	return addressTraits(*email), nil
}

type SourceEmailConsent struct {
	Address  string
	Evidence confirmations.Evidence
}

// ImportSourceEmailConsentIn records a native form answer only when the address belongs to the Contact of the submission,
// and says whether it did.
func (m *Module) ImportSourceEmailConsentIn(ctx context.Context, s *scoped.Scoped, contactID int64, in SourceEmailConsent) (bool, error) {
	address, evidence := in.Address, in.Evidence
	holder, err := m.ResolveID(ctx, s, AliasKeys{Email: &address})
	if err != nil || holder != contactID {
		return false, err
	}
	err = m.confirmations.ImportIn(ctx, s, confirmations.ConfirmInput{
		Channel: channels.Email, Destination: address, Evidence: evidence,
	})
	if validation.IsRefusal(err) {
		// Malformed optional evidence does not refuse the Business event.
		return false, nil
	}
	return err == nil, err
}
