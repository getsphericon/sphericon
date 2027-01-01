// Package engagementtracking is the one place Engagement tracking consent is written (ADR 0120,
// ADR 0102): whether the opens and clicks of a Destination's messages may be tracked, `granted` or
// `denied`, per (Workspace, Channel, Destination). Its truth is the
// `<channel>.engagement_tracking_granted` / `_denied` Event, published in the transaction of the
// derived row the send path and the recorder read. Observations are ordered as every consent
// fact's (ADR 0154), on the Destination's `everything` consent stamp: provenance first (a `denied`
// applies from anyone, and only the person's own grant lifts one, ADR 0121), then time (an older
// observation changes nothing and joins the Contact's history as contact.consent_superseded; a tie
// goes to the refusal). Ordering by time is why an observation dated after now is not taken as it
// is: a grant dated ahead would outrank every refusal the person makes until that moment, so it is
// refused (ErrInFuture), and a refusal dated ahead (a client clock ahead of ours) would outrank the
// person's own later grant, so it is taken as occurring now. It also answers the effective consent
// of a Destination: its consent, else the Workspace's default.
package engagementtracking

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"time"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/confirmationbounds"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingconsent"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingdecision"
)

// State is whether a Destination agreed to be tracked.
type State = trackingconsent.State

// The states of a consent.
const (
	Granted = trackingconsent.Granted
	Denied  = trackingconsent.Denied
)

// Provenance is who recorded a consent: the person on a page reached from a message (page), a
// member on the Contact card (manual), the customer through the API or an import (imported), an
// On-site form's checkbox (onsite_form).
type Provenance = provenance.Tracking

// The provenances of a consent.
const (
	Page       = provenance.Page
	Manual     = provenance.Manual
	Imported   = provenance.ImportedTracking
	OnsiteForm = provenance.OnsiteForm
)

// Decision is whether a Destination's opens and clicks are tracked: the effective consent, and the
// Workspace's Engagement tracking default, which decides for a Destination with no consent.
type Decision = trackingdecision.Decision

// The decisions: track, or don't.
const (
	Track     = trackingdecision.Track
	DontTrack = trackingdecision.DontTrack
)

// Reading is what a Destination's consent reads as: granted or denied as recorded, or default
// where nothing is recorded.
type Reading string

// The readings of a consent.
const (
	ReadingGranted Reading = "granted"
	ReadingDenied  Reading = "denied"
	ReadingDefault Reading = "default"
)

// Outcome is what became of an observation.
type Outcome string

// The outcomes of an observation: it set the consent, or it occurred before the consent standing
// and changed nothing (ADR 0154).
const (
	Applied    Outcome = "applied"
	Superseded Outcome = "superseded"
)

// The refusals of a consent observation.
var (
	// ErrRefusalStands refuses a grant over a standing `denied` that is not the person's own:
	// only the person lifts a refusal (ADR 0121).
	ErrRefusalStands = validation.Conflict("engagement tracking: the destination refused tracking, and only the person can lift a refusal",
		i18n.ErrorsEngagementTrackingRefused)
	// ErrChannel refuses a Channel whose messages track no engagement, so whose Destinations take
	// no consent.
	ErrChannel = validation.RefuseField(fieldname.Channel, "engagement tracking: a channel without tracking takes no consent",
		i18n.ErrorsEngagementTrackingChannel)
	// ErrInFuture refuses a grant said to occur after now: it would outrank every real refusal.
	ErrInFuture = validation.RefuseField(fieldname.OccurredAt, "engagement tracking: occurredAt of a grant must not be in the future",
		i18n.ErrorsEngagementTrackingInFuture)
	// ErrNoEmail refuses a Contact's email consent for a Contact without an email address.
	ErrNoEmail = validation.RefuseField(fieldname.Email, "engagement tracking: the contact has no email", i18n.ErrorsContactEmailMissing)
	// ErrNoPhone refuses a Contact's SMS or WhatsApp consent for a Contact without a phone.
	ErrNoPhone = validation.RefuseField(fieldname.Phone, "engagement tracking: the contact has no phone", i18n.ErrorsContactPhoneMissing)
	// ErrNotTheContacts refuses a member's observation, on the Contact card, of a Destination the
	// Contact does not hold.
	ErrNotTheContacts = validation.RefuseField(fieldname.Destination, "engagement tracking: the destination is not the contact's",
		i18n.ErrorsEngagementTrackingNotTheContacts)
	// ErrDestinationEmpty and ErrDestinationInvalid refuse a Destination that is none of its
	// Channel's: empty, or not an address, a number in E.164 or a Telegram user id.
	ErrDestinationEmpty   = validation.RefuseField(fieldname.Destination, "engagement tracking: destination must not be empty", i18n.ErrorsDestinationEmpty)
	ErrDestinationInvalid = validation.RefuseField(fieldname.Destination, "engagement tracking: destination is not valid for the channel", i18n.ErrorsDestinationInvalid)
	// ErrContactNotFound: no such Contact in the Workspace.
	ErrContactNotFound = validation.NotFound("engagement tracking: contact not found", i18n.ErrorsContactNotFound)
	// errState and errProvenance refuse a value outside their closed sets.
	errState      = validation.RefuseField(fieldname.State, "engagement tracking: unknown state", i18n.ErrorsEngagementTrackingState)
	errProvenance = validation.Refuse("engagement tracking: unknown provenance", i18n.ErrorsEngagementTrackingProvenance)
)

// The unique constraint of the consent's table (ADR 0106): one consent per (Channel, Destination),
// which a write reaches only under the Destination's consent stamp, so no two writers race it.
var _ = db.Declare(
	db.Fault("engagement_tracking_consents_ws_channel_dest", "every write holds the Destination's consent stamp first and reads the row under it"),
)

// consentColumn tells whether the messages of ch track engagement (ADR 0083), so whether its
// Destinations take a consent, with the Contact's column holding one: the email address, the phone
// number in E.164; "" on Telegram, whose Destinations are the user ids the Contact's own Bindings
// name. Every per-Channel read of a Contact's Destination goes through it.
func consentColumn(ch channels.Channel) (column string, ok bool) {
	switch ch {
	case channels.Email:
		return contact.FieldEmail, true
	case channels.SMS, channels.WhatsApp:
		return contact.FieldPhone, true
	case channels.Telegram:
		return "", true
	}
	return "", false
}

// Module records and reads the Engagement tracking consent of a Workspace's Destinations. It
// publishes each consent's proof in the transaction of the scope it is given, through the bus.
type Module struct {
	bus        *events.Bus
	stamps     *consentstamps.Module
	superseded *consentstamps.Superseded
	locks      *contactlock.Module
	now        func() time.Time
}

// New builds the module over the bus whose transactions its operations join and the Instance
// clock, which dates an observation that states no time.
func New(bus *events.Bus, now func() time.Time) *Module {
	return &Module{bus: bus, stamps: consentstamps.New(), superseded: consentstamps.NewSuperseded(bus), locks: contactlock.New(), now: now}
}

// RecordInput is one observation of a Destination's consent.
type RecordInput struct {
	Channel     channels.Channel
	Destination string
	State       State
	Provenance  Provenance
	// OccurredAt is when the person gave or refused the consent; the zero time is now.
	OccurredAt time.Time
	// Captured says a grant was given through the link of a Captured message (ADR 0058): it holds only
	// for a send that is captured too. A refusal is never limited.
	Captured bool
}

// Consent is the Engagement tracking consent of one Destination: what it reads as, who recorded
// it, and whether the Destination is tracked.
type Consent struct {
	// ID is the id of the recorded row; zero while nothing is recorded.
	ID          int64
	Channel     channels.Channel
	Destination string
	State       Reading
	// Provenance and UpdatedAt are nil while nothing is recorded.
	Provenance *Provenance
	Effective  Decision
	UpdatedAt  *time.Time
	// Captured says a grant through a Captured message's link sits on the row: State and Effective
	// are read without it, as for every send that delivers outside (ForCapture reads it).
	Captured bool
}

// ForCapture is c as a message reads it that is captured, or not: a grant given through a Captured
// message's link counts only for a captured one.
func (c Consent) ForCapture(captured bool) Consent {
	if captured && c.Captured {
		c.State, c.Effective = ReadingGranted, Track
	}
	return c
}

// Recorded is what an observation did and the consent that stands after it.
type Recorded struct {
	Outcome Outcome
	Consent Consent
}

// Record records an observation of a Destination's consent in a transaction of its own; see
// RecordIn.
func (m *Module) Record(ctx context.Context, s *scoped.Scoped, in RecordInput) (Recorded, error) {
	var out Recorded
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		var err error
		out, err = m.RecordIn(ctx, ts, in)
		return err
	})
	return out, err
}

// RecordIn records an observation of a Destination's consent inside the bus transaction s is bound
// to, and returns what it did with the consent that stands after it. Provenance is checked first:
// a `denied` applies from any provenance, a `granted` over a standing `denied` only through
// GrantFromPreference with fresh proof, else ErrRefusalStands. Then time (consentstamps): an observation
// older than the one that set consent changes nothing and is recorded as contact.consent_superseded for
// the Contact holding the Destination (Superseded), once however often it is replayed, whether or
// not it agrees with the consent standing; the observation that set the consent, replayed, records
// nothing at all. An observation that changes the state or the
// provenance writes the row and publishes its Channel's Event; one that repeats the consent
// standing only moves its stamp. Only the Channels open today take one (ErrChannel), and a grant
// in the future is ErrInFuture.
func (m *Module) RecordIn(ctx context.Context, s *scoped.Scoped, in RecordInput) (Recorded, error) {
	r, err := m.record(ctx, s, in, nil)
	if err != nil {
		return Recorded{}, err
	}
	dflt, err := defaultOf(ctx, s)
	if err != nil {
		return Recorded{}, err
	}
	return Recorded{Outcome: r.outcome, Consent: consentOf(r.in.Channel, r.in.Destination, r.standing, dflt)}, nil
}

// recorded is what record did: its outcome, the observation as it was checked, and the consent
// row that stands after it (nil for none).
type recorded struct {
	outcome  Outcome
	in       RecordInput
	standing *ent.EngagementTrackingConsent
}

// record is RecordIn without reading the consent that results: an import has no use for it.
func (m *Module) record(ctx context.Context, s *scoped.Scoped, in RecordInput, proof *destinationproof.Proof) (recorded, error) {
	in, err := m.checked(in)
	if err != nil {
		return recorded{}, err
	}
	if proof != nil {
		if err := proof.Require(s.WorkspaceID(), in.Channel, in.Destination); err != nil {
			return recorded{}, err
		}
		in.Captured = proof.Captured()
	}
	key := consentstamps.Everything(in.Channel, in.Destination)
	stamp, err := m.stamps.Hold(ctx, s, key)
	if err != nil {
		return recorded{}, err
	}
	standing, err := standingOf(ctx, s, in.Channel, in.Destination)
	if err != nil {
		return recorded{}, err
	}
	if in.State == Granted && standing != nil && standing.State == Denied && proof == nil {
		return recorded{}, ErrRefusalStands
	}
	if in.State == Granted && in.Captured {
		standing, err = m.recordCaptured(ctx, s, standing, in, proof != nil)
		if err != nil {
			return recorded{}, err
		}
		return recorded{outcome: Applied, in: in, standing: standing}, nil
	}
	admitted, err := m.stamps.AdmitHeld(ctx, s, stamp, consentstamps.Observation{
		Key: key, Fact: consentstamps.EngagementTracking, Occurred: consentorder.At(in.OccurredAt), Refusal: in.State == Denied,
	})
	if err != nil {
		return recorded{}, err
	}
	outcome := Applied
	switch {
	case !admitted && standing != nil && !standing.CapturedGrant && standing.State == in.State && stamp.SetBy(consentstamps.EngagementTracking, in.OccurredAt):
		// The observation that set the consent, replayed: it changes nothing and is no history.
	case !admitted:
		outcome = Superseded
		err = m.publishSuperseded(ctx, s, in)
	case standing == nil || standing.CapturedGrant || standing.State != in.State || standing.Provenance != in.Provenance:
		holder, holderErr := m.holderOf(ctx, s, in.Channel, in.Destination)
		if holderErr != nil {
			return recorded{}, holderErr
		}
		if proof != nil && holder == 0 {
			return recorded{}, ErrContactNotFound
		}
		standing, err = m.write(ctx, s, standing, in, holder)
	}
	if err != nil {
		return recorded{}, err
	}
	return recorded{outcome: outcome, in: in, standing: standing}, nil
}

// recordCaptured records a grant given through the link of a Captured message beside standing,
// which it never replaces: a real grant stands as it is, a refusal stays a refusal for every send
// that delivers outside, and the Destination's consent stamp does not move, so no later decision is
// ordered against it. proven is the person's own page, without which the Destination needs no holder.
func (m *Module) recordCaptured(ctx context.Context, s *scoped.Scoped, standing *ent.EngagementTrackingConsent, in RecordInput, proven bool) (*ent.EngagementTrackingConsent, error) {
	if standing != nil && (standing.CapturedGrant || standing.State == Granted) {
		return standing, nil
	}
	holder, err := m.holderOf(ctx, s, in.Channel, in.Destination)
	if err != nil {
		return nil, err
	}
	if proven && holder == 0 {
		return nil, ErrContactNotFound
	}
	var row *ent.EngagementTrackingConsent
	if standing == nil {
		row, err = s.EngagementTrackingConsent().Create().
			SetChannel(in.Channel).SetDestination(in.Destination).SetState(Granted).SetProvenance(in.Provenance).SetCapturedGrant(true).
			Save(ctx)
	} else {
		row, err = s.EngagementTrackingConsent().UpdateOneID(standing.ID).ClearErasureContactID().SetCapturedGrant(true).Save(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("record captured engagement tracking grant: %w", err)
	}
	return row, m.bus.PublishIn(events.WithCause(ctx, events.Backfill()), s, &contactevents.EngagementTrackingGranted{
		WorkspaceID: s.WorkspaceID(), ContactID: holder, Channel: in.Channel, Destination: in.Destination,
		Provenance: in.Provenance, OccurredAt: in.OccurredAt, Captured: true,
	})
}

// checked is in normalized, or its refusal: an open Channel, the Destination as the Channel's
// Destinations are stored, a known state and provenance, and the time it occurred: now when it
// states none, and never after now (a grant dated later is ErrInFuture, a refusal is taken as now).
func (m *Module) checked(in RecordInput) (RecordInput, error) {
	dest, err := destinationOf(in.Channel, in.Destination)
	if err != nil {
		return RecordInput{}, err
	}
	in.Destination = dest
	if engagementtrackingconsent.StateValidator(in.State) != nil {
		return RecordInput{}, errState
	}
	if (in.Provenance == provenance.Merge && in.State != Denied) || engagementtrackingconsent.ProvenanceValidator(in.Provenance) != nil {
		return RecordInput{}, errProvenance
	}
	now := m.now()
	switch {
	case in.OccurredAt.IsZero():
		in.OccurredAt = now
	case in.OccurredAt.After(now) && in.State == Denied:
		// A refusal is never bounced for a clock ahead of ours: it is taken as occurring now.
		in.OccurredAt = now
	case in.OccurredAt.After(now):
		return RecordInput{}, ErrInFuture
	}
	return in, nil
}

// destinationOf is raw as its Channel's Destinations are stored, normalized as an opt-out's are
// (unsubscribes.Destination), or this module's refusal of it: a Channel that takes no consent is
// ErrChannel.
func destinationOf(channel channels.Channel, raw string) (string, error) {
	if _, ok := consentColumn(channel); !ok {
		return "", ErrChannel
	}
	// The consent's row bounds its Destination: its owner checks the bound, as the opt-outs do.
	if err := validation.MaxLength(fieldname.Destination, raw, confirmationbounds.ConsentDestinationMaxLength); err != nil {
		return "", err
	}
	dest, err := unsubscribes.Destination(channel, raw)
	switch {
	case errors.Is(err, unsubscribes.ErrDestinationEmpty):
		return "", ErrDestinationEmpty
	case errors.Is(err, unsubscribes.ErrDestinationInvalid):
		return "", ErrDestinationInvalid
	}
	return dest, err
}

// write sets the consent of in's Destination to in's state and provenance, over standing (nil
// when none is recorded), and publishes its Channel's Event naming holder, in the transaction s is
// bound to. The Destination's stamp is held, so nobody else writes the row meanwhile.
func (m *Module) write(ctx context.Context, s *scoped.Scoped, standing *ent.EngagementTrackingConsent, in RecordInput, holder int64) (*ent.EngagementTrackingConsent, error) {
	var (
		row *ent.EngagementTrackingConsent
		err error
	)
	if standing == nil {
		row, err = s.EngagementTrackingConsent().Create().
			SetChannel(in.Channel).SetDestination(in.Destination).SetState(in.State).SetProvenance(in.Provenance).
			Save(ctx)
	} else {
		row, err = s.EngagementTrackingConsent().UpdateOneID(standing.ID).
			ClearErasureContactID().SetState(in.State).SetProvenance(in.Provenance).SetCapturedGrant(false).
			Save(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("record engagement tracking consent: %w", err)
	}
	// A merge records one contact.merged, not another observation by the person.
	if in.Provenance == provenance.Merge {
		return row, nil
	}
	fact := contactevents.EngagementTracking{
		WorkspaceID: s.WorkspaceID(), ContactID: holder, Channel: in.Channel, Destination: in.Destination,
		Provenance: in.Provenance, OccurredAt: in.OccurredAt,
	}
	var proof events.DomainEvent = &contactevents.EngagementTrackingGranted{EngagementTracking: fact}
	if in.State == Denied {
		proof = &contactevents.EngagementTrackingDenied{EngagementTracking: fact}
	}
	if err := m.bus.PublishIn(ctx, s, proof); err != nil {
		return nil, err
	}
	return row, nil
}

// publishSuperseded records an observation older than the consent standing as
// contact.consent_superseded for the Contacts holding its Destination (ADR 0154).
func (m *Module) publishSuperseded(ctx context.Context, s *scoped.Scoped, in RecordInput) error {
	observation := events.ObservationTrackingGranted
	if in.State == Denied {
		observation = events.ObservationTrackingDenied
	}
	return m.superseded.Publish(ctx, s, consentstamps.Everything(in.Channel, in.Destination), contactevents.ConsentSuperseded{
		Observation: observation, Provenance: string(in.Provenance), ObservedAt: in.OccurredAt, DedupID: supersededKey(in),
	})
}

// supersededKey is the dedup key of an observation's contact.consent_superseded: the same
// observation replayed is the same Event, so a sync that sends it again records nothing twice. It
// is a hash, so the key names no Destination.
func supersededKey(in RecordInput) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%s\x00%s\x00%s\x00%s\x00%d",
		in.Channel, in.Destination, in.State, in.Provenance, in.OccurredAt.UTC().Truncate(time.Microsecond).UnixMicro()))
	return "engagement-tracking-superseded:" + hex.EncodeToString(sum[:])
}

// holderOf is the Contact holding destination on channel, locked against its Erasure to the end
// of the transaction (contactlock), 0 when none does. A Telegram user id is held by the
// Contact of its first Binding, the one Contact the Event names; a Visitor's Binding reaches no
// Contact (ADR 0171).
func (m *Module) holderOf(ctx context.Context, s *scoped.Scoped, channel channels.Channel, destination string) (int64, error) {
	if column, _ := consentColumn(channel); column != "" {
		c, err := m.locks.Reference(ctx, s, predicate.Contact(sql.FieldEQ(column, destination)))
		switch {
		case ent.IsNotFound(err):
			return 0, nil
		case err != nil:
			return 0, fmt.Errorf("find the destination's contact: %w", err)
		}
		return c.ID, nil
	}
	ids, err := bindings.NewReads().TelegramUserContacts(ctx, s, destination)
	if err != nil {
		return 0, fmt.Errorf("find the destination's contact: %w", err)
	}
	if len(ids) == 0 {
		return 0, nil
	}
	return m.locks.Referenced(ctx, s, ids[0])
}

// ContactConsents is the consent of each Destination of a Contact.
type ContactConsents struct {
	Destinations []Consent
}

// ContactConsentsOfInput is a Contact and what the caller has read of it.
type ContactConsentsOfInput struct {
	Contact *ent.Contact
	// TelegramUsers are the Telegram users of the Contact's own chats.
	TelegramUsers []string
	// Rows are the rows eligibility.ConsentRows holds of a set of Destinations that includes the
	// Contact's.
	Rows []*ent.EngagementTrackingConsent
}

// ContactConsentsOf is the consent of each Destination of the Contact: its email address, its phone
// and its Telegram users. A Contact without any has none. A Destination's row is the one kept by one
// of its keys (destkey).
func (m *Module) ContactConsentsOf(ctx context.Context, s *scoped.Scoped, in ContactConsentsOfInput) (ContactConsents, error) {
	return m.consentsOf(ctx, s, destinationsOf(in.Contact, in.TelegramUsers), rowsByKey(in.Rows))
}

// consentsOf is the consent of each of held, from the rows by the Channel and the key each is stored
// by, under the Workspace's default.
func (m *Module) consentsOf(ctx context.Context, s *scoped.Scoped, held []destination, rows map[destination]*ent.EngagementTrackingConsent) (ContactConsents, error) {
	dflt, err := defaultOf(ctx, s)
	if err != nil {
		return ContactConsents{}, err
	}
	out := ContactConsents{Destinations: []Consent{}}
	for _, d := range held {
		var row *ent.EngagementTrackingConsent
		for _, key := range destkey.Keys(d.channel, d.address) {
			if row = rows[destination{channel: d.channel, address: key}]; row != nil {
				break
			}
		}
		out.Destinations = append(out.Destinations, consentOf(d.channel, d.address, row, dflt))
	}
	return out, nil
}

// rowsByKey is rows by the Channel and the key each is stored by.
func rowsByKey(rows []*ent.EngagementTrackingConsent) map[destination]*ent.EngagementTrackingConsent {
	return lo.SliceToMap(rows, func(r *ent.EngagementTrackingConsent) (destination, *ent.EngagementTrackingConsent) {
		return destination{channel: r.Channel, address: r.Destination}, r
	})
}

// MemberInput is a member's observation, on the Contact card, of one of the Contact's
// Destinations: the person refused or agreed to tracking by another route (a call, a reply).
type MemberInput struct {
	Channel     channels.Channel
	Destination string
	State       State
}

// RecordByMember records a member's observation of one of a Contact's Destinations as manual,
// occurring now, in a transaction of its own, by the rules of RecordIn: a refusal always applies,
// a grant over a standing `denied` is ErrRefusalStands. A Destination the Contact does not hold is
// ErrNotTheContacts, and a Contact the Workspace does not have is ErrContactNotFound.
func (m *Module) RecordByMember(ctx context.Context, s *scoped.Scoped, contactID int64, in MemberInput) (Recorded, error) {
	var out Recorded
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		c, err := contactOf(ctx, ts, contactID)
		if err != nil {
			return err
		}
		address, err := destinationOf(in.Channel, in.Destination)
		if err != nil {
			return err
		}
		users, err := bindings.NewReads().OwnTelegramUsers(ctx, ts, c.ID)
		if err != nil {
			return fmt.Errorf("list the contact's telegram users: %w", err)
		}
		held := destinationsOf(c, users)
		if !slices.Contains(held, destination{channel: in.Channel, address: address}) {
			return ErrNotTheContacts
		}
		out, err = m.RecordIn(ctx, ts, RecordInput{Channel: in.Channel, Destination: address, State: in.State, Provenance: Manual})
		return err
	})
	return out, err
}

// destination is one Destination of a Contact on a Channel, in its stored form.
type destination struct {
	channel channels.Channel
	address string
}

// DestinationsOf is each Channel's Destinations the Contact c holds now: its email address, its
// phone, and the Telegram users of its own chats, once each in the order telegramUsers lists them (a
// Visitor's Binding reaches no Contact, ADR 0171). A Channel it has none on has no entry. It is the
// one place a Contact's Destinations are told.
func DestinationsOf(c *ent.Contact, telegramUsers []string) map[channels.Channel][]string {
	out := map[channels.Channel][]string{}
	if c.Email != nil {
		out[channels.Email] = []string{c.Email.String()}
	}
	if c.Phone != nil {
		out[channels.SMS] = []string{*c.Phone}
		out[channels.WhatsApp] = []string{*c.Phone}
	}
	if users := lo.Uniq(lo.Compact(telegramUsers)); len(users) > 0 {
		out[channels.Telegram] = users
	}
	return out
}

// destinationsOf is the Destinations of c that take a consent, as DestinationsOf tells them, the
// Telegram users ascending.
func destinationsOf(c *ent.Contact, telegramUsers []string) []destination {
	held := DestinationsOf(c, slices.Sorted(slices.Values(telegramUsers)))
	var out []destination
	for _, ch := range channels.All() {
		for _, address := range held[ch] {
			out = append(out, destination{channel: ch, address: address})
		}
	}
	return out
}

// contactOf is the Contact contactID of the Workspace, or ErrContactNotFound.
func contactOf(ctx context.Context, s *scoped.Scoped, contactID int64) (*ent.Contact, error) {
	c, err := s.Contact().Get(ctx, contactID)
	if ent.IsNotFound(err) {
		return nil, ErrContactNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read contact: %w", err)
	}
	return c, nil
}

// Of is the consent of destination on channel, stored as it is (the Channel's normalized form),
// and its effective consent under the Workspace's default as it stands now: the one answer for one
// Destination the send path and the recorder read.
func (m *Module) Of(ctx context.Context, s *scoped.Scoped, channel channels.Channel, destination string) (Consent, error) {
	row, err := standingOf(ctx, s, channel, destination)
	if err != nil {
		return Consent{}, err
	}
	dflt, err := defaultOf(ctx, s)
	if err != nil {
		return Consent{}, err
	}
	return consentOf(channel, destination, row, dflt), nil
}

// ErrNotFound is the refusal of an Engagement tracking consent the Workspace does not have.
var ErrNotFound = validation.NotFound("engagement tracking: consent not found", i18n.ErrorsEngagementTrackingConsentNotFound)

// List returns one page of the Workspace's recorded consents, newest first by id, the one list /api reads (ADR 0342).
func (m *Module) List(ctx context.Context, s *scoped.Scoped, p pagination.Params) (pagination.Page[*ent.EngagementTrackingConsent], error) {
	return pagination.List(ctx, p, s.EngagementTrackingConsent().Query().Order(ent.Desc(engagementtrackingconsent.FieldID)))
}

// Read returns the recorded consent of the Workspace with the given id; ErrNotFound when it has none.
func (m *Module) Read(ctx context.Context, s *scoped.Scoped, id int64) (*ent.EngagementTrackingConsent, error) {
	row, err := s.EngagementTrackingConsent().Get(ctx, id)
	return row, db.NotFoundAs(err, ErrNotFound)
}

// Refused reports whether a refusal of destination's tracking on channel stands, as Of reads its
// consent: the state recorded alone, which the Workspace's default has no part in, so the default
// is not read.
func (m *Module) Refused(ctx context.Context, s *scoped.Scoped, channel channels.Channel, destination string) (bool, error) {
	row, err := standingOf(ctx, s, channel, destination)
	if err != nil {
		return false, err
	}
	return row != nil && row.State == Denied, nil
}

// Observation is an observation of one Destination of a Contact, as a Contact intake row carries
// it: the state, and when it occurred (the zero time is now).
type Observation struct {
	State      State
	OccurredAt time.Time
}

// ContactObservations are the observations a Contact intake row carries, per Destination of the
// Contact; Email is nil when it carries none for the email address, SMS when it carries none for
// the phone on SMS, WhatsApp on WhatsApp.
type ContactObservations struct {
	Email    *Observation
	SMS      *Observation
	WhatsApp *Observation
}

// RefusalsOf is the part of o that refuses tracking: what an intake row that leaves its Contact as
// it is still records, since a refusal only narrows (ADR 0138).
func RefusalsOf(o ContactObservations) ContactObservations {
	refusal := func(ob *Observation) *Observation {
		if ob == nil || ob.State != Denied {
			return nil
		}
		return ob
	}
	return ContactObservations{Email: refusal(o.Email), SMS: refusal(o.SMS), WhatsApp: refusal(o.WhatsApp)}
}

// ImportInput is what a Contact intake row records: the Contact's email address and phone ("" when
// it has none), and the observations the row carries for them.
type ImportInput struct {
	Email        string
	Phone        string
	Observations ContactObservations
}

// ImportIn records the observations an intake row carries for a Contact, as imported, inside the
// bus transaction s is bound to: one for the email address of a Contact without one is ErrNoEmail,
// one for the phone of a Contact without one ErrNoPhone, so an import row never drops it silently.
func (m *Module) ImportIn(ctx context.Context, s *scoped.Scoped, in ImportInput) error {
	if err := m.importOne(ctx, s, channels.Email, in.Email, in.Observations.Email, ErrNoEmail); err != nil {
		return err
	}
	if err := m.importOne(ctx, s, channels.SMS, in.Phone, in.Observations.SMS, ErrNoPhone); err != nil {
		return err
	}
	return m.importOne(ctx, s, channels.WhatsApp, in.Phone, in.Observations.WhatsApp, ErrNoPhone)
}

// importOne records the observation o of destination on channel as imported; none is nothing, and
// one without a destination is missing.
func (m *Module) importOne(ctx context.Context, s *scoped.Scoped, channel channels.Channel, destination string, o *Observation, missing error) error {
	if o == nil {
		return nil
	}
	if destination == "" {
		return missing
	}
	_, err := m.record(ctx, s, RecordInput{
		Channel: channel, Destination: destination, State: o.State, Provenance: Imported, OccurredAt: o.OccurredAt,
	}, nil)
	return err
}

// Effective is whether a Destination whose consent is state (nil when none is recorded) is
// tracked under the Workspace's default dflt.
func Effective(state *State, dflt Decision) Decision {
	switch {
	case state == nil:
		return dflt
	case *state == Granted:
		return Track
	default:
		return DontTrack
	}
}

// defaultOf is the Engagement tracking default of the Workspace of s, as it stands in the
// transaction s is bound to.
func defaultOf(ctx context.Context, s *scoped.Scoped) (Decision, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return "", fmt.Errorf("read the engagement tracking default: %w", err)
	}
	return ws.EngagementTrackingDefault, nil
}

// UntrackedWhere is the effective consent in SQL, over many Destinations at once: it keeps the rows
// of the table it is applied to whose Destination, in their column (the stored, normalized form:
// a Contact's `email`, an Outbound message's `destination`), is not tracked on channel under the
// Workspace's default dflt, matched in the row's own Workspace. It is Effective as a predicate: a
// Destination is tracked when its consent is granted, or when none is recorded and the default is
// to track. A NULL column has no consent: it reads as the default.
func UntrackedWhere(channel channels.Channel, dflt Decision, column string) func(*sql.Selector) {
	return func(outer *sql.Selector) {
		outer.Where(Untracked(outer, channel, dflt, column))
	}
}

// Untracked is UntrackedWhere as a predicate over outer, for a caller that puts it inside an
// expression of its own: a Condition's engagement count, unknown where the Destination is not
// tracked (ADR 0123).
func Untracked(outer *sql.Selector, channel channels.Channel, dflt Decision, column string) *sql.Predicate {
	// Every Workspace-owned table names its Workspace in the same column (WorkspaceMixin).
	return sql.Not(trackedIn(outer.C(engagementtrackingconsent.FieldWorkspaceID), outer.C(column), channel, dflt))
}

// UntrackedAmongWhere keeps the rows of the table it is applied to with a Destination in their list
// column (a JSON array of stored Destinations, an Outbound message's `destinations`) that is not
// tracked on channel under dflt, matched in the row's own Workspace. A NULL list holds none.
func UntrackedAmongWhere(channel channels.Channel, dflt Decision, column string) func(*sql.Selector) {
	return func(outer *sql.Selector) {
		// raw sql: the list's elements as rows, a set-returning function in FROM, which ent's
		// builder has no form for; its one column is `value`. A jsonb function is Postgres's, and
		// its column is quoted as Postgres quotes it, before a selector takes the table (the
		// predicate may write the column out as is).
		listed := sql.Dialect(dialect.Postgres).Table("jsonb_array_elements_text(" + outer.C(column) + ")").As("tracking_listed")
		destination := listed.C("value")
		// Every Workspace-owned table names its Workspace in the same column (WorkspaceMixin).
		untracked := sql.Select(destination).From(listed).Where(sql.Not(
			trackedIn(outer.C(engagementtrackingconsent.FieldWorkspaceID), destination, channel, dflt)))
		outer.Where(sql.Exists(untracked))
	}
}

// trackedIn is whether the Destination in destination (a column holding its stored form) is
// tracked on channel under dflt in the Workspace in workspaceColumn. With the default resolved
// here, one EXISTS decides: under track, a Destination is tracked unless a denied is recorded;
// under dont_track, only when a granted is.
func trackedIn(workspaceColumn, destination string, channel channels.Channel, dflt Decision) *sql.Predicate {
	state, exists := Granted, sql.Exists
	if dflt == Track {
		state, exists = Denied, sql.NotExists
	}
	return exists(recordedOf(workspaceColumn, destination, channel, state))
}

// readingOf is how a recorded consent reads.
func readingOf(s trackingconsent.State) Reading {
	switch s {
	case trackingconsent.Granted:
		return ReadingGranted
	case trackingconsent.Denied:
		return ReadingDenied
	}
	panic("engagementtracking: unknown consent state " + string(s))
}

// consentOf is the Consent of destination on channel whose row is row, nil when none is recorded.
func consentOf(channel channels.Channel, destination string, row *ent.EngagementTrackingConsent, dflt Decision) Consent {
	out := Consent{Channel: channel, Destination: destination, State: ReadingDefault, Effective: Effective(nil, dflt)}
	if row == nil {
		return out
	}
	out.ID = row.ID
	out.Captured = row.CapturedGrant
	out.Provenance = &row.Provenance
	out.UpdatedAt = &row.UpdatedAt
	// A grant that is only a Captured message's reads as nothing recorded; a refusal stays.
	if row.CapturedGrant && row.State == Granted {
		return out
	}
	out.State = readingOf(row.State)
	out.Effective = Effective(&row.State, dflt)
	return out
}

// standingOf is the consent row of destination on channel, nil when none is recorded. On sms the
// row is the number's or, once the Contact whose phone it was is erased, its hash's
// (engagementtrackingunchecked), never both: an observation of the number writes the hash's row
// when one stands, and an Erasure rekeys the number's only where no hash's stands.
func standingOf(ctx context.Context, s *scoped.Scoped, channel channels.Channel, destination string) (*ent.EngagementTrackingConsent, error) {
	row, err := s.EngagementTrackingConsent().Query().Where(
		engagementtrackingconsent.ChannelEQ(channel),
		engagementtrackingconsent.DestinationIn(destkey.Keys(channel, destination)...),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read engagement tracking consent: %w", err)
	}
	return row, nil
}
