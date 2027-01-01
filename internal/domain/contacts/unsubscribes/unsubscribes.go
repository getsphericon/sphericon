// Package unsubscribes is the one place an Unsubscribe row is written (ADR 0001, ADR 0102): a
// per-(Channel, Destination, Sending source) opt-out, keyed by the Destination so it outlives the
// Contact. The modules that decide an opt-out (channelstop for a stop in the Channel, the
// unsubscribe use case for a link or an API call) record it through the Module; each operation runs
// inside the transaction s is bound to.
package unsubscribes

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/confirmationbounds"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

var (
	// ErrDestinationEmpty: the destination is blank after normalization.
	ErrDestinationEmpty = validation.RefuseField(fieldname.Destination, "consent: destination must not be empty", i18n.ErrorsDestinationEmpty)
	// ErrDestinationInvalid: the destination is not what the Channel's Destinations are.
	ErrDestinationInvalid = validation.RefuseField(fieldname.Destination, "consent: destination is not valid for the channel",
		i18n.ErrorsDestinationInvalid)
	// ErrLiftEmailOnly: the lift of an opt-out on another Channel than email: a stop on SMS or Telegram is undone
	// in the Channel (ADR 0270).
	ErrLiftEmailOnly = validation.RefuseField(fieldname.Channel, "consent: only an email opt-out is lifted", i18n.ErrorsUnsubscribeLiftEmailOnly)
	// ErrNotFound: no such Unsubscribe in this Workspace.
	ErrNotFound = validation.NotFound("unsubscribe: not found", i18n.ErrorsUnsubscribeNotFound)
	// ErrNotLiftable: the opt-out standing was not recorded by an API token (ADR 0270). LiftRecorded returns it
	// as a NotLiftableError, which names how the person stopped.
	ErrNotLiftable = validation.Conflict("unsubscribe: only an opt-out an API token recorded is lifted by one", i18n.ErrorsUnsubscribeNotLiftable).
			Coded(validation.CodeUnsubscribeNotLiftable)
)

// NotLiftableError is ErrNotLiftable with the `via` of the opt-out that stands, which the answer
// carries so the customer's page can say how the person comes back. A stored opt-out that says none
// has the zero Via.
type NotLiftableError struct{ Via unsubscribevia.Via }

func (e *NotLiftableError) Error() string {
	return ErrNotLiftable.Error() + " (via " + string(e.Via) + ")"
}
func (e *NotLiftableError) Unwrap() error { return ErrNotLiftable }

// Module records, lifts and reads the opt-outs of a Workspace.
type Module struct {
	// stamps orders the consent observations of a Destination (ADR 0154), and locks holds the
	// Contact an opt-out names.
	stamps *consentstamps.Module
	locks  *contactlock.Module
	// bus publishes the return's Event and Audit entry in the transaction of the scope it is given.
	bus *events.Bus
}

// New builds the opt-outs module over the bus whose transactions its operations join.
func New(bus *events.Bus) *Module {
	return &Module{stamps: consentstamps.New(), locks: contactlock.New(), bus: bus}
}

// Destination is raw as the opt-outs of channel store it, or its refusal: an address in its Email
// case that is one bare address (validation.Email), a phone number in E.164 (PhoneNumber), or a
// Telegram user id; one longer than the contract's ConsentDestination is refused, blank is
// ErrDestinationEmpty, anything else ErrDestinationInvalid. Add applies
// it to every opt-out, and a caller that reads the opt-out back by its Destination uses it too.
func Destination(channel channels.Channel, raw string) (string, error) {
	if err := validation.MaxLength(fieldname.Destination, raw, confirmationbounds.ConsentDestinationMaxLength); err != nil {
		return "", err
	}
	switch channel {
	case channels.SMS, channels.WhatsApp:
		return PhoneNumber(raw)
	case channels.Email:
		address, err := EmailDestination(raw)
		return address.String(), err
	case channels.Telegram:
	}
	dest := strings.TrimSpace(raw)
	if dest == "" {
		return "", ErrDestinationEmpty
	}
	if !suppressions.ValidDestination(channel, dest) {
		return "", ErrDestinationInvalid
	}
	return dest, nil
}

// EmailDestination is a destination on email: the address in its Email case (ADR 0244), refused in the
// opt-outs' own words (ErrDestinationEmpty, ErrDestinationInvalid), not validation.ParseEmail's.
func EmailDestination(raw string) (emailaddress.Address, error) {
	address, err := emailaddress.Parse(raw)
	switch {
	case errors.Is(err, emailaddress.ErrRequired):
		return "", ErrDestinationEmpty
	case err != nil:
		return "", ErrDestinationInvalid
	}
	return address, nil
}

// PhoneNumber is a destination on a phone Channel: the number in E.164, which must carry its country code
// (a Confirmation or an opt-out has no Contact country to read a local number with).
func PhoneNumber(destination string) (string, error) {
	if strings.TrimSpace(destination) == "" {
		return "", ErrDestinationEmpty
	}
	number, err := phone.Normalize(destination, "")
	if err != nil {
		return "", ErrDestinationInvalid
	}
	return number, nil
}

// OptOut is one Unsubscribe to record.
type OptOut struct {
	Channel     channels.Channel
	Destination string
	Source      sendingsource.Source
	// ContactID is the Contact the Destination belongs to, 0 when none does.
	ContactID int64
	// Via is how the person stopped, on every Channel (ADR 0213); Add refuses an opt-out without it.
	Via unsubscribevia.Via
	// At is when the person stopped (ADR 0154).
	At consentorder.Occurrence
}

// Change is what an observation of a stop did.
type Change struct {
	// ContactID is the Contact the opt-out holds, or zero for an unlinked stop.
	ContactID int64
	// ID is the opt-out the observation wrote, 0 when it wrote none: one stood already.
	ID int64
	// Superseded says the observation occurred before the opt-out state standing (a return that
	// lifted it, or a later stop) and changed nothing (ADR 0154).
	Superseded bool
}

// The unique constraint of the Unsubscribe's table (ADR 0106): one opt-out per (Channel,
// Destination, Sending source), which Add and AddPhone insert ON CONFLICT DO NOTHING and
// the Erasure's step (unsubscribesunchecked) rekeys to a hash only where no opt-out holds it.
var _ = db.Declare(
	db.Fault("unsubscribes_ws_channel_dest_source",
		"Add and AddPhone insert ON CONFLICT (workspace_id, channel, destination, sending_source, automation_id, topic_id) DO NOTHING, and unsubscribesunchecked.ErasePhone rekeys a number to its hash under the Contact's Erasure only where no opt-out holds the hash"),
)

// Add writes o unless it stands already, and returns the id of the row it wrote, 0 when it wrote
// none: a repeated opt-out (a second click, a concurrent request) adds no row, and changes the one
// standing only when it was an API token's and this one is not: that one takes over its `via`
// (takeOver). The id names
// this opt-out until it is lifted, so a fact keyed by it is new for every new opt-out. A stop that
// occurred before the opt-out state standing (a return that lifted it, a later stop) is superseded
// and writes nothing (ADR 0154). A Contact gone by now (erased between a send and the click) leaves
// the opt-out unlinked: it is keyed by its Destination, which is held to the Channel's rule
// (Destination).
func (m *Module) Add(ctx context.Context, s *scoped.Scoped, o OptOut) (Change, error) {
	if err := unsubscribe.ViaValidator(o.Via); err != nil {
		return Change{}, fmt.Errorf("unsubscribes: an opt-out says how the person stopped: %w", err)
	}
	dest, err := Destination(o.Channel, o.Destination)
	if err != nil {
		return Change{}, err
	}
	o.Destination = dest
	k := consentstamps.Key{Channel: o.Channel, Destination: dest, Source: o.Source}
	admitted, err := m.stamps.Admit(ctx, s, consentstamps.Observation{Key: k, Fact: consentstamps.OptOut, Occurred: o.At, Refusal: true})
	if err != nil || !admitted {
		return Change{Superseded: err == nil}, err
	}
	key := Key{Channel: o.Channel, Destination: o.Destination, Source: o.Source}
	if o.Via, err = m.reopen(ctx, s, key, o.Via); err != nil {
		return Change{}, err
	}
	create := s.Unsubscribe().Create().
		SetChannel(o.Channel).
		SetDestination(o.Destination).
		SetVia(o.Via).
		SetSendingSource(o.Source.Kind()).
		SetNillableAutomationID(o.Source.AutomationRef()).
		SetNillableTopicID(o.Source.TopicRef())
	contactID, err := m.locks.Referenced(ctx, s, o.ContactID)
	if err != nil {
		return Change{}, fmt.Errorf("lock the opt-out's contact: %w", err)
	}
	if contactID != 0 {
		create.SetContactID(contactID)
	}
	id, err := m.insertOrTakeOver(ctx, s, create, o.Via, key.match())
	return Change{ID: id, ContactID: contactID}, err
}

// reopen removes the opt-out k names when the person returned from it through a Captured message's
// link, so the opt-out made now is a new one, which stops captured sends too, and returns the `via`
// it takes: the removed one's when an API token now says again what the person said themselves
// (takeOver's rule).
func (m *Module) reopen(ctx context.Context, s *scoped.Scoped, k Key, via unsubscribevia.Via) (unsubscribevia.Via, error) {
	returned, err := s.Unsubscribe().Query().Where(append(k.match(), unsubscribe.ReturnedByCapture(true))...).Only(ctx)
	if ent.IsNotFound(err) {
		return via, nil
	}
	if err != nil {
		return "", fmt.Errorf("find the returned opt-out: %w", err)
	}
	if err := s.Unsubscribe().DeleteOneID(returned.ID).Exec(ctx); err != nil {
		return "", fmt.Errorf("replace the returned opt-out: %w", err)
	}
	if via == unsubscribevia.API && returned.Via != nil {
		return *returned.Via, nil
	}
	return via, nil
}

// takeOver is a later opt-out by another route than an API token's, of a (Channel, Destination,
// Sending source) an `api` opt-out stands for already (ADR 0270, ADR 0277): the person
// refused in their own hand, so the standing opt-out takes the later one's `via` and the customer's
// server no longer lifts it. Any `via` but `api` takes over, whatever it is; an `api` one never
// takes over another, and nothing else about the row changes. It is no new opt-out, so the caller
// counts no second unsubscribe. where names the opt-out.
func (m *Module) takeOver(ctx context.Context, s *scoped.Scoped, via unsubscribevia.Via, where ...predicate.Unsubscribe) error {
	if !consentorder.TakesOver(unsubscribevia.API, via) {
		return nil
	}
	_, err := s.Unsubscribe().Update().
		Where(append(where, unsubscribe.ViaEQ(unsubscribevia.API))...).
		SetVia(via).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("take over the opt-out: %w", err)
	}
	return nil
}

// LiftInput names the opt-out the customer's server asks to lift.
type LiftInput struct {
	Channel channels.Channel
	// Destination is the address as the caller has it: LiftRecorded normalises it.
	Destination string
	Source      sendingsource.Source
	// At is when the server asked (ADR 0154).
	At consentorder.Occurrence
}

// Lifted is what LiftRecorded did.
type Lifted struct {
	// Lifted reports an opt-out deleted: none standing, or one older than the return, lifts nothing.
	Lifted bool
	// ID is the lifted opt-out's id, 0 when none was lifted.
	ID int64
	// ContactID is the Contact the lifted opt-out named, 0 when it named none.
	ContactID int64
	// Destination is the address in its stored form, which the opt-out was looked up by.
	Destination string
}

// LiftRecorded lifts the opt-out in names, for the customer's server, at in.At (ADR 0270): only an opt-out
// whose `via` is `api`, which an API token recorded. One with any other `via` (a link, a mailbox
// provider, a Member's, an import, an Action's, ...) is refused with a NotLiftableError naming it,
// and none standing lifts nothing. It lifts that one Sending source alone, takes its place in the
// order of consent observations (ADR 0154) and records no consent: a Suppression and a Confirmation
// stand as they were. Email only (ErrLiftEmailOnly), and the address is held to the Channel's rule
// (Destination). The return's Event is the caller's to publish.
func (m *Module) LiftRecorded(ctx context.Context, s *scoped.Scoped, in LiftInput) (Lifted, error) {
	switch in.Channel {
	case channels.Email:
	case channels.SMS, channels.WhatsApp, channels.Telegram:
		return Lifted{}, ErrLiftEmailOnly
	}
	address, err := EmailDestination(in.Destination)
	if err != nil {
		return Lifted{}, err
	}
	stamp := consentstamps.Key{Channel: in.Channel, Destination: address.String(), Source: in.Source}
	// The stamp is held before the row is read, so a stop that races the lift is either before it
	// (and refuses it) or after it, as every observation of the key (ADR 0154).
	held, err := m.stamps.Hold(ctx, s, stamp)
	if err != nil {
		return Lifted{}, err
	}
	none := Lifted{Destination: address.String()}
	row, err := m.Get(ctx, s, Key{Channel: in.Channel, Destination: address.String(), Source: in.Source})
	if ent.IsNotFound(err) {
		return none, nil
	}
	if err != nil {
		return Lifted{}, fmt.Errorf("find opt-out: %w", err)
	}
	if row.Via == nil || *row.Via != unsubscribevia.API {
		return Lifted{}, &NotLiftableError{Via: lo.FromPtr(row.Via)}
	}
	admitted, err := m.stamps.AdmitHeld(ctx, s, held, consentstamps.Observation{Key: stamp, Fact: consentstamps.OptOut, Occurred: in.At})
	if err != nil || !admitted {
		return none, err
	}
	if err := s.Unsubscribe().DeleteOneID(row.ID).Exec(ctx); err != nil {
		return Lifted{}, fmt.Errorf("lift opt-out: %w", err)
	}
	return Lifted{Lifted: true, ID: row.ID, ContactID: lo.FromPtr(row.ContactID), Destination: address.String()}, nil
}

// insertOrTakeOver writes create ON CONFLICT on the Unsubscribe's key DO NOTHING, and returns the id
// of the row it wrote. It returns 0 when it wrote none: the opt-out where names stands already, and
// via may take it over (takeOver).
func (m *Module) insertOrTakeOver(ctx context.Context, s *scoped.Scoped, create *scoped.UnsubscribeScopedCreate, via unsubscribevia.Via,
	where []predicate.Unsubscribe,
) (int64, error) {
	id, err := create.
		OnConflictColumns(unsubscribe.FieldWorkspaceID, unsubscribe.FieldChannel, unsubscribe.FieldDestination, unsubscribe.FieldSendingSource, unsubscribe.FieldAutomationID, unsubscribe.FieldTopicID).
		DoNothing().
		ID(ctx)
	added, err := db.Inserted(err)
	if err != nil {
		return 0, fmt.Errorf("record opt-out: %w", err)
	}
	if !added {
		return 0, m.takeOver(ctx, s, via, where...)
	}
	return id, nil
}

// Key names one opt-out: a Destination on a Channel, from a Sending source.
type Key struct {
	Channel     channels.Channel
	Destination string
	Source      sendingsource.Source
}

// match is the predicates that select the opt-out k names.
func (k Key) match() []predicate.Unsubscribe {
	return []predicate.Unsubscribe{
		unsubscribe.ChannelEQ(k.Channel),
		unsubscribe.DestinationEQ(k.Destination),
		FromSource(k.Source),
	}
}

// Get is the opt-out k names.
func (m *Module) Get(ctx context.Context, s *scoped.Scoped, k Key) (*ent.Unsubscribe, error) {
	return s.Unsubscribe().Query().Where(k.match()...).Only(ctx)
}

// OptedOutOfEverything reports whether the Channel-wide opt-out of destination on channel stands.
func (m *Module) OptedOutOfEverything(ctx context.Context, s *scoped.Scoped, channel channels.Channel, destination string) (bool, error) {
	stands, err := s.Unsubscribe().Query().Where(everything(channel, destination)...).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("read the opt-out of everything: %w", err)
	}
	return stands, nil
}

// List returns one page of the Workspace's Unsubscribes, newest first by id, the one list /api reads (ADR 0342).
func (m *Module) List(ctx context.Context, s *scoped.Scoped, p pagination.Params) (pagination.Page[*ent.Unsubscribe], error) {
	return pagination.List(ctx, p, s.Unsubscribe().Query().Order(ent.Desc(unsubscribe.FieldID)))
}

// Read returns the Unsubscribe of the Workspace with the given id; ErrNotFound when it has none.
func (m *Module) Read(ctx context.Context, s *scoped.Scoped, id int64) (*ent.Unsubscribe, error) {
	row, err := s.Unsubscribe().Get(ctx, id)
	return row, db.NotFoundAs(err, ErrNotFound)
}

// FromSource matches the opt-outs of the Sending source src: its kind, and the Automation of an
// `automation` source, the Topic of a `topic` one, or none of any other.
func FromSource(src sendingsource.Source) predicate.Unsubscribe {
	kind := unsubscribe.SendingSourceEQ(src.Kind())
	if id, ok := src.AutomationID(); ok {
		return unsubscribe.And(kind, unsubscribe.AutomationID(id), unsubscribe.TopicIDIsNil())
	}
	if id, ok := src.TopicID(); ok {
		return unsubscribe.And(kind, unsubscribe.AutomationIDIsNil(), unsubscribe.TopicID(id))
	}
	return unsubscribe.And(kind, unsubscribe.AutomationIDIsNil(), unsubscribe.TopicIDIsNil())
}

// SourceOf is the Sending source u opted out of, or validation.ErrSendingSourceInvalid for a row whose kind
// and Automation or Topic disagree, which no write of this module makes.
func SourceOf(u *ent.Unsubscribe) (sendingsource.Source, error) {
	return validation.SendingSourceOf(u.SendingSource, u.AutomationID, u.TopicID)
}

// AddPhoneInput is a stop of a phone number from every message of the Workspace on one of the
// Channels keyed by a number.
type AddPhoneInput struct {
	// Channel is sms or whatsapp.
	Channel channels.Channel
	// Number is the phone number in E.164.
	Number string
	// Via is how the person stopped, which the Contact card shows.
	Via unsubscribevia.Via
	// At is when the person stopped (ADR 0154).
	At consentorder.Occurrence
}

// AddPhone records the Channel-wide opt-out of a phone number on in.Channel (scope `everything`, the
// number in E.164), naming the Contact whose phone it is, unless it stands already (by the number
// or by its hash), and returns the id of the row it wrote, 0 when it wrote none: a number already
// opted out changes nothing, and keeps the way it first stopped. A stop older than the number's
// opt-out state is superseded, as Add's.
func (m *Module) AddPhone(ctx context.Context, s *scoped.Scoped, in AddPhoneInput) (Change, error) {
	number := in.Number
	admitted, err := m.stamps.Admit(ctx, s, consentstamps.Observation{Key: consentstamps.Everything(in.Channel, number), Fact: consentstamps.OptOut, Occurred: in.At, Refusal: true})
	if err != nil || !admitted {
		return Change{Superseded: err == nil}, err
	}
	// The opt-out of an erased person is kept by the hash of the number (unsubscribesunchecked): a
	// second row by the number itself would not conflict with it.
	hashed, err := s.Unsubscribe().Query().Where(
		unsubscribe.ChannelEQ(in.Channel),
		unsubscribe.DestinationEQ(phone.Hash(number)),
		FromSource(sendingsource.Everything()),
	).Exist(ctx)
	if err != nil {
		return Change{}, fmt.Errorf("find opt-out: %w", err)
	}
	if hashed {
		return Change{}, nil
	}

	create := s.Unsubscribe().Create().
		SetChannel(in.Channel).
		SetDestination(number).
		SetSendingSource(sendingsource.KindEverything).
		SetVia(in.Via)
	var holder int64
	c, err := m.locks.Reference(ctx, s, contact.Phone(number))
	switch {
	case err == nil:
		holder = c.ID
		create.SetContactID(holder)
	case !ent.IsNotFound(err):
		return Change{}, fmt.Errorf("find the number's contact: %w", err)
	}
	id, err := m.insertOrTakeOver(ctx, s, create, in.Via, everything(in.Channel, number))
	return Change{ID: id, ContactID: holder}, err
}

// LiftPhoneInput identifies a return of a number on a phone Channel.
type LiftPhoneInput struct {
	Channel channels.Channel
	Number  string
	At      consentorder.Occurrence
}

// LiftPhone lifts only the Channel stop. A WhatsApp START also lifts source opt-outs (LiftStart).
func (m *Module) LiftPhone(ctx context.Context, s *scoped.Scoped, in LiftPhoneInput) (Lift, error) {
	return m.liftEverything(ctx, s, in.Channel, in.Number, in.At)
}

// LiftEmailInput identifies an email return from the opt-out of everything.
type LiftEmailInput struct {
	Address string
	At      consentorder.Occurrence
}

// returnByCapture records a return through the link of a Captured message (ADR 0058) on the
// opt-out where names, which stays: it is lifted for captured sends alone. The consent stamp of key
// does not move, so no stop is ordered against this return. It reports whether it marked one now.
func (m *Module) returnByCapture(ctx context.Context, s *scoped.Scoped, key consentstamps.Key, where []predicate.Unsubscribe) (bool, error) {
	if _, err := m.stamps.Hold(ctx, s, key); err != nil {
		return false, err
	}
	n, err := s.Unsubscribe().Update().
		Where(append(where, unsubscribe.ReturnedByCapture(false))...).
		SetReturnedByCapture(true).
		Save(ctx)
	if err != nil {
		return false, fmt.Errorf("record the captured return: %w", err)
	}
	return n > 0, nil
}

// LiftEmail lifts the opt-out of everything of an email address: the person confirmed a fresh
// confirmation link, which occurred at the given time (ADR 0013). A per-source opt-out stays. It reports whether an opt-out was
// lifted: none to lift, or a return older than the address's opt-out state (the person left after
// it, ADR 0154), lifts nothing. A captured proof deletes nothing (returnByCapture). The return's
// Event is the caller's to publish.
func (m *Module) LiftEmail(ctx context.Context, s *scoped.Scoped, in LiftEmailInput, proof destinationproof.Proof) (bool, error) {
	if err := proof.Require(s.WorkspaceID(), channels.Email, in.Address); err != nil {
		return false, err
	}
	if proof.Captured() {
		return m.returnByCapture(ctx, s, consentstamps.Everything(channels.Email, in.Address), everything(channels.Email, in.Address))
	}
	lift, err := m.liftEverything(ctx, s, channels.Email, in.Address, in.At)
	return lift.Lifted, err
}

// PhoneOptOut is the Channel-wide opt-out of a phone number on channel, nil when it has none.
func (m *Module) PhoneOptOut(ctx context.Context, s *scoped.Scoped, channel channels.Channel, number string) (*ent.Unsubscribe, error) {
	u, err := s.Unsubscribe().Query().Where(everything(channel, number)...).Order(ent.Asc(unsubscribe.FieldID)).First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find opt-out: %w", err)
	}
	return u, nil
}

// PhoneNumbersOf are the numbers of the opt-outs on channel that name the Contact: its phone's, and those of
// numbers it had before, which an Erasure keeps by their hash (unsubscribesunchecked).
func (m *Module) PhoneNumbersOf(ctx context.Context, s *scoped.Scoped, channel channels.Channel, contactID int64) ([]string, error) {
	numbers, err := s.Unsubscribe().Query().
		Where(unsubscribe.ChannelEQ(channel), unsubscribe.ContactID(contactID)).
		Unique(true).
		Select(unsubscribe.FieldDestination).
		Strings(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the contact's %s opt-outs: %w", channel, err)
	}
	return numbers, nil
}

// everything is the Channel-wide opt-out of destination on channel, by any key it is kept by
// (destkey): a STOP, a START and the Contact card find an erased person's SMS opt-out when the
// number comes back.
func everything(channel channels.Channel, destination string) []predicate.Unsubscribe {
	return Key{Channel: channel, Destination: destination, Source: sendingsource.Everything()}.storedMatch()
}

func (k Key) storedMatch() []predicate.Unsubscribe {
	return []predicate.Unsubscribe{
		unsubscribe.ChannelEQ(k.Channel),
		unsubscribe.DestinationIn(destkey.Keys(k.Channel, k.Destination)...),
		FromSource(k.Source),
	}
}

// liftEverything deletes the Channel-wide opt-out of destination on channel, once a return that
// occurred at is admitted over the opt-out state (ADR 0154).
func (m *Module) liftEverything(ctx context.Context, s *scoped.Scoped, channel channels.Channel, destination string, at consentorder.Occurrence) (Lift, error) {
	obs := consentstamps.Observation{Key: consentstamps.Everything(channel, destination), Fact: consentstamps.OptOut, Occurred: at}
	admitted, err := m.stamps.Admit(ctx, s, obs)
	if err != nil || !admitted {
		return Lift{}, err
	}
	deleted, err := s.Unsubscribe().Delete().Where(everything(channel, destination)...).Exec(ctx)
	if err != nil {
		return Lift{}, fmt.Errorf("lift opt-out: %w", err)
	}
	return Lift{Admitted: true, Lifted: deleted > 0}, nil
}

// Lift is what a return did to an opt-out of everything.
type Lift struct {
	// Admitted is false for a return older than the opt-out state, which changed nothing (ADR 0154).
	Admitted bool
	// Lifted reports an opt-out deleted: an admitted return with none to lift lifts nothing.
	Lifted bool
}

// LiftTelegram lifts the Channel-wide opt-out of a Telegram user: they asked to receive again, at
// at, by unblocking a bot or by starting one. Nothing to lift is a no-op. Only the `everything`
// scope is lifted: a source-scoped opt-out the person chose by a link in a message stays. It
// reports whether the return was admitted and whether it lifted an opt-out.
func (m *Module) LiftTelegram(ctx context.Context, s *scoped.Scoped, destination string, at consentorder.Occurrence) (Lift, error) {
	return m.liftEverything(ctx, s, channels.Telegram, destination, at)
}

// FollowInput names the Unsubscribes Follow carries: those the Contact's old destination From holds
// on Channel, recorded for its new one To, at At.
type FollowInput struct {
	Channel   channels.Channel
	From, To  string
	ContactID int64
	At        time.Time
}

// Follow records every Unsubscribe that the old destination holds for the new one, with the same
// Sending source and the way it was made (ADR 0270, ADR 0265): the person's opt-out is theirs, not
// the mailbox's, and a change of address opens no way round it. The old destination keeps its rows, and a source the new destination
// holds an Unsubscribe of already keeps that one. A Confirmation and a Suppression are not touched.
// It returns the Sending sources of the Unsubscribes it wrote, which the caller records as carried.
func (m *Module) Follow(ctx context.Context, s *scoped.Scoped, in FollowInput) ([]sendingsource.Source, error) {
	rows, err := s.Unsubscribe().Query().
		Where(unsubscribe.ChannelEQ(in.Channel), unsubscribe.DestinationIn(destkey.Keys(in.Channel, in.From)...)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the old destination's opt-outs: %w", err)
	}
	var carried []sendingsource.Source
	for _, row := range rows {
		src, err := SourceOf(row)
		if err != nil {
			return nil, fmt.Errorf("read the sending source of opt-out %d: %w", row.ID, err)
		}
		// The opt-out keeps the way it was made (ADR 0270): the address changing opens no way round.
		via := lo.FromPtr(row.Via)
		if via == "" {
			via = unsubscribevia.AddressChange
		}
		change, err := m.Add(ctx, s, OptOut{
			Channel: in.Channel, Destination: in.To, Source: src, ContactID: in.ContactID,
			Via: via, At: consentorder.At(in.At),
		})
		if err != nil {
			return nil, err
		}
		if change.ID != 0 {
			carried = append(carried, src)
		}
	}
	return carried, nil
}
