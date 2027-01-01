// Package consentstamps orders the Consent observations of a Destination (ADR 0154): it keeps when
// the observation that set each consent state occurred (its stamp), and lets a new observation
// change that state only when it occurred later. The owners of the states (unsubscribes,
// confirmations, engagementtracking) ask it before they write, after their provenance checks: time orders only the
// observations allowed to replace each other. It and its Erasure step (consentstampsunchecked) are
// the one place a ConsentStamp row is written, and each function runs inside the transaction s is
// bound to.
package consentstamps

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/consentstamp"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// SourceOf is the Sending source the stamp st is kept for, or validation.ErrSendingSourceInvalid for a row
// whose kind and Automation or Topic disagree, which no write of this module makes.
func SourceOf(st *ent.ConsentStamp) (sendingsource.Source, error) {
	return validation.SendingSourceOf(st.SendingSource, st.AutomationID, st.TopicID)
}

// ErrNoOccurrence refuses an observation applied without the time it occurred, a caller's bug.
var ErrNoOccurrence = errors.New("consent: an observation needs the time it occurred")

// Fact is the consent state an observation sets.
type Fact int

const (
	// OptOut is the opt-out state of a (Channel, Destination, Sending source): an Unsubscribe, or
	// the return that lifted it.
	OptOut Fact = iota
	// Confirmation is the Confirmation state of a (Channel, Destination): a Confirmation, or the
	// opt-out of everything that withdrew it. It is stamped on the `everything` source.
	Confirmation
	// EngagementTracking is the Engagement tracking consent of a (Channel, Destination): a
	// `granted` or a `denied` (ADR 0120). It has no Sending source, so it is stamped on the
	// `everything` source, as a Confirmation is.
	EngagementTracking
	// WhatsAppStart orders source refusals against a keyword even when the source had no row yet.
	WhatsAppStart
)

// Key is what a consent state belongs to.
type Key struct {
	Channel     channels.Channel
	Destination string
	Source      sendingsource.Source
}

// Everything is the Key of destination's `everything` source on channel: its Channel-wide opt-out,
// and the Confirmation and Engagement tracking consent, which are stamped on it.
func Everything(channel channels.Channel, destination string) Key {
	return Key{Channel: channel, Destination: destination, Source: sendingsource.Everything()}
}

// The unique constraint of the stamp's table: one row per key, which Hold inserts ON CONFLICT DO
// NOTHING before it locks it.
var _ = db.Declare(
	db.Fault("consent_stamps_ws_channel_dest_source", "Hold inserts ON CONFLICT (workspace_id, channel, destination, sending_source, automation_id, topic_id) DO NOTHING"),
)

// Module orders the Consent observations. It holds nothing: every call takes the scope whose
// transaction it runs in.
type Module struct{}

// New builds the module.
func New() *Module { return &Module{} }

// Held is the stamp row of a key, locked by Hold to the end of the transaction.
type Held struct{ row *ent.ConsentStamp }

// SetBy reports whether the observation that set fact, as Hold read the stamp, occurred at at,
// compared as the stamp stores it: that observation, replayed.
func (h *Held) SetBy(fact Fact, at time.Time) bool {
	set := stampOf(h.row, fact)
	return set != nil && set.At.Equal(stored(at))
}

// Hold locks the stamp row of k to the end of the transaction, making it if there is none, and
// returns it: the observations of one key are handled one at a time, so a comparison and the write
// it allows are one step. An owner holds it before it reads the state it decides on, then admits its
// observation on it (AdmitHeld). A transaction that also locks the Contact who holds the email address
// (contactlock.Lock) takes that lock first, as a change of the address and the person's press of
// Confirm do. The key-share lock of a row that names the Contact is taken after the stamp, and waits
// for neither.
func (m *Module) Hold(ctx context.Context, s *scoped.Scoped, k Key) (*Held, error) {
	k = Stored(k)
	err := s.ConsentStamp().Create().
		SetChannel(k.Channel).
		SetDestination(k.Destination).
		SetSendingSource(k.Source.Kind()).
		SetNillableAutomationID(k.Source.AutomationRef()).
		SetNillableTopicID(k.Source.TopicRef()).
		OnConflictColumns(consentstamp.FieldWorkspaceID, consentstamp.FieldChannel, consentstamp.FieldDestination, consentstamp.FieldSendingSource, consentstamp.FieldAutomationID, consentstamp.FieldTopicID).
		DoNothing().
		Exec(ctx)
	if _, err := db.Inserted(err); err != nil {
		return nil, fmt.Errorf("make the consent stamp: %w", err)
	}
	q := s.ConsentStamp().Query().Where(of(k)...)
	q.Modify(func(sel *entsql.Selector) { sel.For(entsql.LockNoKeyUpdate) })
	row, err := q.Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("lock the consent stamp: %w", err)
	}
	return &Held{row: row}, nil
}

// StoreRefused keeps that store says the Destination of k refuses, on the stamp Hold locks, and
// reports whether it was kept already: the store repeating what it last said (ADR 0384).
func (m *Module) StoreRefused(ctx context.Context, s *scoped.Scoped, k Key, store string) (bool, error) {
	held, err := m.Hold(ctx, s, k)
	if err != nil {
		return false, err
	}
	if slices.Contains(held.row.RefusingStores, store) {
		return true, nil
	}
	return false, setRefusingStores(ctx, s, held, append(held.row.RefusingStores, store))
}

// StoreNotRefused drops what StoreRefused kept of store: its next refusal is a new one. It makes no
// stamp where there is none.
func (m *Module) StoreNotRefused(ctx context.Context, s *scoped.Scoped, k Key, store string) error {
	row, err := m.Stamp(ctx, s, k)
	if err != nil || row == nil || !slices.Contains(row.RefusingStores, store) {
		return err
	}
	held, err := m.Hold(ctx, s, k)
	if err != nil {
		return err
	}
	return setRefusingStores(ctx, s, held, lo.Without(held.row.RefusingStores, store))
}

func setRefusingStores(ctx context.Context, s *scoped.Scoped, h *Held, stores []string) error {
	if err := s.ConsentStamp().UpdateOneID(h.row.ID).SetRefusingStores(stores).Exec(ctx); err != nil {
		return fmt.Errorf("keep the stores that refuse: %w", err)
	}
	h.row.RefusingStores = stores
	return nil
}

// Stamp is the stamp of the key k, nil when it has none: OccurredAt reads it.
func (m *Module) Stamp(ctx context.Context, s *scoped.Scoped, k Key) (*ent.ConsentStamp, error) {
	row, err := s.ConsentStamp().Query().Where(of(Stored(k))...).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the consent stamp: %w", err)
	}
	return row, nil
}

// OccurredAt is when the consent state fact occurred (ADR 0154): the time the stamp st keeps for
// it, as the observation that set it stated (an imported opt-out's stated time), else recorded,
// when its row was recorded. st is nil where the key has no stamp.
func OccurredAt(st *ent.ConsentStamp, fact Fact, recorded time.Time) time.Time {
	if st != nil {
		if set := stampOf(st, fact); set != nil {
			return set.At
		}
	}
	return recorded
}

// Stored is the key k's stamp is stored by: on sms the number's hash (phone.Hash), never the
// number, so a stamp holds nothing an Erasure would have to find and remove (ADR 0021); on the
// other Channels the Destination, as its opt-out is kept.
func Stored(k Key) Key {
	switch k.Channel {
	case channels.SMS, channels.WhatsApp:
		// An observation through the WhatsApp user id of an erased person knows only the hash
		// (ADR 0155).
		k.Destination = phone.Erased(k.Destination)
	case channels.Email, channels.Telegram: // Keep the destination as the stamp key.
	}
	return k
}

// Observation is a Consent observation of a key: the state it sets, when it occurred, and whether
// it stops or withdraws consent (a refusal) rather than giving it.
type Observation struct {
	Key      Key
	Fact     Fact
	Occurred consentorder.Occurrence
	// Refusal is true for an observation that stops or withdraws consent.
	Refusal bool
}

// Admit reports whether the observation in may set its Fact of its Key, and stamps it when it may:
// when nothing has set the state yet, or it occurred later than what did. Within one bot the later
// is the higher number; otherwise the later time, and of two of the same moment the refusal wins,
// so a tie leaves an opt-out standing. A state already as the observation would set it is stamped
// too: the person said it again, later. An observation not admitted changes nothing. The stamp is
// Hold's, stored by Stored's key.
func (m *Module) Admit(ctx context.Context, s *scoped.Scoped, in Observation) (bool, error) {
	if in.Occurred.At.IsZero() {
		return false, ErrNoOccurrence
	}
	// Serialize a WhatsApp source refusal with START in Channel-before-source order.
	// Neither a Channel STOP nor an in-app resume changes the last keyword.
	switch in.Key.Channel {
	case channels.WhatsApp:
		if in.Refusal && in.Fact == OptOut && in.Key.Source != sendingsource.Everything() {
			channel, err := m.Hold(ctx, s, Everything(in.Key.Channel, in.Key.Destination))
			if err != nil {
				return false, err
			}
			if !consentorder.Later(consentorder.At(stored(in.Occurred.At)), stampOf(channel.row, WhatsAppStart), true) {
				return false, nil
			}
		}
	case channels.Email, channels.SMS, channels.Telegram:
	}
	h, err := m.Hold(ctx, s, in.Key)
	if err != nil {
		return false, err
	}
	return m.AdmitHeld(ctx, s, h, in)
}

// AdmitHeld is Admit on the stamp the caller holds already (Hold), which is in's Key's.
func (m *Module) AdmitHeld(ctx context.Context, s *scoped.Scoped, h *Held, in Observation) (bool, error) {
	fact, o, refusal := in.Fact, in.Occurred, in.Refusal
	if o.At.IsZero() {
		return false, ErrNoOccurrence
	}
	o.At = stored(o.At)
	row := h.row
	if !consentorder.Later(o, stampOf(row, fact), refusal) {
		return false, nil
	}
	update := s.ConsentStamp().UpdateOneID(row.ID)
	switch fact {
	case OptOut:
		update.SetOptOutOccurredAt(o.At)
		if o.IntegrationID != 0 && o.Sequence != 0 {
			update.SetOptOutIntegrationID(o.IntegrationID).SetOptOutSequence(o.Sequence)
		} else {
			update.ClearOptOutIntegrationID().ClearOptOutSequence()
		}
	case Confirmation:
		update.SetConfirmationOccurredAt(o.At)
	case WhatsAppStart:
		update.SetWhatsappStartOccurredAt(o.At)
	case EngagementTracking:
		update.SetEngagementTrackingOccurredAt(o.At)
	}
	if err := update.Exec(ctx); err != nil {
		return false, fmt.Errorf("stamp the consent: %w", err)
	}
	return true, nil
}

// stored is at as the database keeps it, to the microsecond: an observation is compared as it
// would be read back.
func stored(at time.Time) time.Time { return at.UTC().Truncate(time.Microsecond) }

// stampOf is the Occurrence that set fact on row, nil when nothing has.
func stampOf(row *ent.ConsentStamp, fact Fact) *consentorder.Occurrence {
	switch fact {
	case OptOut:
		if row.OptOutOccurredAt == nil {
			return nil
		}
		o := consentorder.Occurrence{At: *row.OptOutOccurredAt}
		if row.OptOutIntegrationID != nil && row.OptOutSequence != nil {
			o.IntegrationID, o.Sequence = *row.OptOutIntegrationID, *row.OptOutSequence
		}
		return &o
	case Confirmation:
		if row.ConfirmationOccurredAt == nil {
			return nil
		}
		return &consentorder.Occurrence{At: *row.ConfirmationOccurredAt}
	case WhatsAppStart:
		if row.WhatsappStartOccurredAt == nil {
			return nil
		}
		return &consentorder.Occurrence{At: *row.WhatsappStartOccurredAt}
	case EngagementTracking:
		if row.EngagementTrackingOccurredAt == nil {
			return nil
		}
		return &consentorder.Occurrence{At: *row.EngagementTrackingOccurredAt}
	}
	return nil
}

func of(k Key) []predicate.ConsentStamp {
	return []predicate.ConsentStamp{
		consentstamp.ChannelEQ(k.Channel),
		consentstamp.DestinationEQ(k.Destination),
		consentstamp.SendingSourceEQ(k.Source.Kind()),
		automationOf(k.Source),
		topicOf(k.Source),
	}
}

// automationOf matches the stamps of src's Automation: its id on an `automation` source, none on
// any other.
func automationOf(src sendingsource.Source) predicate.ConsentStamp {
	if id, ok := src.AutomationID(); ok {
		return consentstamp.AutomationID(id)
	}
	return consentstamp.AutomationIDIsNil()
}

// topicOf matches the stamps of src's Topic: its id on a `topic` source, none on any other.
func topicOf(src sendingsource.Source) predicate.ConsentStamp {
	if id, ok := src.TopicID(); ok {
		return consentstamp.TopicID(id)
	}
	return consentstamp.TopicIDIsNil()
}
