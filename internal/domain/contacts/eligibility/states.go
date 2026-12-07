package eligibility

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entbinding "github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
)

// State is a Destination's standing on its Channel, as Send eligibility decides a Broadcast to it
// (ADR 0138, 0141): the first layer that blocks it, or that it may receive.
type State string

const (
	// StateNone is a Contact with no Destination on the Channel. The CSV export writes it as an empty
	// cell.
	StateNone State = "none"
	// StateMayReceive is a Destination a Broadcast reaches.
	StateMayReceive State = "may_receive"
	// StateNeedsConfirmation is a Destination the Channel asks a Confirmation of, and that has none.
	StateNeedsConfirmation State = "needs_confirmation"
	// StateOptedOut is a Destination opted out of everything or of Broadcasts.
	StateOptedOut State = "opted_out"
	// StateSuppressed is a Destination with a Suppression standing.
	StateSuppressed State = "suppressed"
)

// OptOut is one scope a Destination opted out of (a Sending source, or everything), when the
// person stopped (ADR 0154) and how, nil on an opt-out recorded before the way was kept.
type OptOut struct {
	Scope sendingsource.Source
	At    time.Time
	Via   *unsubscribe.Via
}

// SuppressionFact is the Suppression standing on a Destination: its reason and when it was made.
type SuppressionFact struct {
	Reason entsuppression.Reason
	At     time.Time
}

// ConfirmationFact is the Confirmation a Destination holds: how it was obtained, when it was
// given (ADR 0154), which its consent stamp keeps, else when it was recorded, and the evidence an
// imported one carries (nil on one that carries none).
type ConfirmationFact struct {
	Provenance             confirmation.Provenance
	At                     time.Time
	Wording, Source, Brand *string
}

// ChannelState is a Contact's standing on one Channel: its Destination there ("" for none, with
// StateNone), its State, and what stands behind it, each read whatever the State is: a suppressed
// Destination still lists the scopes it opted out of.
type ChannelState struct {
	Destination string
	State       State
	// OptOuts are the scopes the Destination opted out of, ordered by scope.
	OptOuts      []OptOut
	Suppression  *SuppressionFact
	Confirmation *ConfirmationFact
}

// ContactStates is a Contact's standing on each Channel of consent: email at its address, sms at
// its phone, Telegram at its Bindings.
type ContactStates struct {
	Email    ChannelState
	SMS      ChannelState
	Telegram ChannelState
}

// On is the Contact's standing on ch.
func (cs ContactStates) On(ch channels.Channel) ChannelState {
	switch ch {
	case channels.Email:
		return cs.Email
	case channels.SMS:
		return cs.SMS
	case channels.Telegram:
		return cs.Telegram
	}
	return ChannelState{}
}

// broadcastMode is the mode a Channel state is decided in: a Broadcast's.
var broadcastMode = Marketing(sendingsource.Broadcasts())

// ChannelStates reads the standing of each of contacts on email, sms and Telegram, keyed by
// Contact id: one entry per Contact given, StateNone on a Channel it has no Destination on. The
// State is Send eligibility's for a Broadcast, the one expression StateIn tests (stateOf), selected
// from the same layers a Check and an Audience read, so none of them disagree; the opt-outs,
// Suppression and Confirmation beside it are the rows those layers match (on sms by the number or its
// hash). The read is set-based: its queries are as many for a page of thousands as for one Contact.
// On Telegram a Contact is reached at each of its Bindings, and its Destination and state are those
// of the Binding that fares best.
func (m *Module) ChannelStates(ctx context.Context, s *ent.Scoped, contacts []*ent.Contact) (map[int64]ContactStates, error) {
	out := make(map[int64]ContactStates, len(contacts))
	if len(contacts) == 0 {
		return out, nil
	}
	ids := lo.Map(contacts, func(c *ent.Contact, _ int) int64 { return c.ID })
	rows, err := contactStates(ctx, s, ids)
	if err != nil {
		return nil, err
	}
	dests := map[channels.Channel][]string{}
	for _, r := range rows {
		for ch, sr := range r.byChannel() {
			dests[ch] = append(dests[ch], destkey.Keys(ch, sr.Destination)...)
		}
	}
	f, err := readFacts(ctx, s, dests)
	if err != nil {
		return nil, err
	}
	none := ChannelState{State: StateNone}
	for _, c := range contacts {
		out[c.ID] = ContactStates{Email: none, SMS: none, Telegram: none}
	}
	for _, r := range rows {
		cs := out[r.ContactID]
		for ch, sr := range r.byChannel() {
			st := f.state(ch, sr)
			switch ch {
			case channels.Email:
				cs.Email = st
			case channels.SMS:
				cs.SMS = st
			case channels.Telegram:
				cs.Telegram = st
			}
		}
		out[r.ContactID] = cs
	}
	return out, nil
}

// stateRow is one Destination of a Contact with the State the layers select for it.
type stateRow struct {
	ContactID   int64
	Destination string
	State       string
}

// contactRow is a Contact's Destination and State on each Channel, as stateOf selects them: a nil
// Destination is none on its Channel.
type contactRow struct {
	ContactID     int64   `sql:"contact_id"`
	Email         *string `sql:"email"`
	EmailState    string  `sql:"email_state"`
	Phone         *string `sql:"phone"`
	SMSState      string  `sql:"sms_state"`
	Telegram      *string `sql:"telegram"`
	TelegramState string  `sql:"telegram_state"`
}

// byChannel is the row's Destination and State on each Channel it has a Destination on.
func (r contactRow) byChannel() map[channels.Channel]stateRow {
	out := map[channels.Channel]stateRow{}
	for ch, d := range map[channels.Channel]struct {
		dest  *string
		state string
	}{
		channels.Email:    {r.Email, r.EmailState},
		channels.SMS:      {r.Phone, r.SMSState},
		channels.Telegram: {r.Telegram, r.TelegramState},
	} {
		if d.dest != nil {
			out[ch] = stateRow{ContactID: r.ContactID, Destination: *d.dest, State: d.state}
		}
	}
	return out
}

// contactStates reads each Contact's Destination and State on email, sms and Telegram, in one query.
func contactStates(ctx context.Context, s *ent.Scoped, ids []int64) ([]contactRow, error) {
	var rows []contactRow
	err := s.Contact().Query().
		Where(contact.IDIn(ids...)).
		Modify(func(sel *sql.Selector) {
			sel.Select(
				sql.As(sel.C(contact.FieldID), "contact_id"),
				sql.As(sel.C(contact.FieldEmail), "email"),
				sql.As(sel.C(contact.FieldPhone), "phone"),
			)
			// raw sql: the State is the CASE StateIn tests (stateOf), selected as a column; ent has no
			// conditional expression.
			sel.AppendSelectExprAs(sql.ExprFunc(stateOf(sel, channels.Email)), "email_state")
			// raw sql: as above, on sms.
			sel.AppendSelectExprAs(sql.ExprFunc(stateOf(sel, channels.SMS)), "sms_state")
			// raw sql: the chat of the best-ranked Binding is a scalar subquery ordered by a CASE.
			sel.AppendSelectExprAs(sql.ExprFunc(bestBinding(sel, entbinding.FieldDestination)), "telegram")
			// raw sql: as the email State, on Telegram.
			sel.AppendSelectExprAs(sql.ExprFunc(stateOf(sel, channels.Telegram)), "telegram_state")
		}).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("channel states: %w", err)
	}
	return rows, nil
}

// destKey names a Destination on a Channel.
type destKey struct {
	channel     channels.Channel
	destination string
}

// facts are the rows behind the Destinations' states, by the Destination each is keyed by.
type facts struct {
	optOuts       map[destKey][]optOutRow
	suppressions  map[destKey][]*ent.Suppression
	confirmations map[destKey][]*ent.Confirmation
	// stamps are the consent stamps of the opt-outs and the Confirmations, by their stored key and
	// Sending source.
	stamps map[destKey]map[sendingsource.Source]*ent.ConsentStamp
}

// optOutRow is an opt-out with its Sending source read back.
type optOutRow struct {
	source sendingsource.Source
	at     time.Time
	via    *unsubscribe.Via
}

// readFacts reads, in one query a store, the opt-outs, the standing Suppressions, the
// Confirmations and the consent stamps of the Destinations, in the order they were made.
func readFacts(ctx context.Context, s *ent.Scoped, dests map[channels.Channel][]string) (facts, error) {
	// of matches the rows of a consent table keyed by one of the Destinations on their Channel: each
	// table names its columns as the Unsubscribe's do.
	of := func(sel *sql.Selector) {
		ps := make([]*sql.Predicate, 0, len(dests))
		for _, ch := range channels.All() {
			ps = append(ps, sql.And(
				sql.EQ(sel.C(unsubscribe.FieldChannel), string(ch)),
				sql.In(sel.C(unsubscribe.FieldDestination), lo.ToAnySlice(dests[ch])...),
			))
		}
		sel.Where(sql.Or(ps...))
	}
	f := facts{optOuts: map[destKey][]optOutRow{}, stamps: map[destKey]map[sendingsource.Source]*ent.ConsentStamp{}}
	optOuts, err := s.Unsubscribe().Query().Where(of).Order(ent.Asc(unsubscribe.FieldID)).All(ctx)
	if err != nil {
		return facts{}, fmt.Errorf("channel states' opt-outs: %w", err)
	}
	for _, u := range optOuts {
		src, err := sendingsource.Of(u.SendingSource, u.AutomationID)
		if err != nil {
			return facts{}, fmt.Errorf("channel states' opt-out %d: %w", u.ID, err)
		}
		k := destKey{u.Channel, u.Destination}
		f.optOuts[k] = append(f.optOuts[k], optOutRow{source: src, at: u.CreatedAt, via: u.Via})
	}
	suppressions, err := s.Suppression().Query().
		Where(of, entsuppression.LiftedAtIsNil()).Order(ent.Asc(entsuppression.FieldID)).All(ctx)
	if err != nil {
		return facts{}, fmt.Errorf("channel states' suppressions: %w", err)
	}
	f.suppressions = lo.GroupBy(suppressions, func(u *ent.Suppression) destKey { return destKey{u.Channel, u.Destination} })
	confirmations, err := s.Confirmation().Query().Where(of).Order(ent.Asc(confirmation.FieldID)).All(ctx)
	if err != nil {
		return facts{}, fmt.Errorf("channel states' confirmations: %w", err)
	}
	f.confirmations = lo.GroupBy(confirmations, func(u *ent.Confirmation) destKey { return destKey{u.Channel, u.Destination} })
	stamped, err := s.ConsentStamp().Query().Where(of).All(ctx)
	if err != nil {
		return facts{}, fmt.Errorf("channel states' consent stamps: %w", err)
	}
	for _, st := range stamped {
		k := destKey{st.Channel, st.Destination}
		src, err := sendingsource.Of(st.SendingSource, st.AutomationID)
		if err != nil {
			return facts{}, fmt.Errorf("channel states' consent stamp %d: %w", st.ID, err)
		}
		if f.stamps[k] == nil {
			f.stamps[k] = map[sendingsource.Source]*ent.ConsentStamp{}
		}
		f.stamps[k][src] = st
	}
	return f, nil
}

// keys are the keys a Destination's rows may be kept by, as the layers match them (destkey).
func keys(channel channels.Channel, destination string) []destKey {
	return lo.Map(destkey.Keys(channel, destination), func(d string, _ int) destKey { return destKey{channel, d} })
}

// state is the ChannelState of the Destination r, with its rows.
func (f facts) state(channel channels.Channel, r stateRow) ChannelState {
	out := ChannelState{Destination: r.Destination, State: State(r.State)}
	ks := keys(channel, r.Destination)
	// A stamp is kept by the number's hash on sms (consentstamps.Stored), whichever key its
	// opt-out is kept by.
	stamps := f.stamps[ks[len(ks)-1]]
	seen := map[sendingsource.Source]bool{}
	for _, k := range ks {
		for _, u := range f.optOuts[k] {
			if seen[u.source] {
				continue
			}
			seen[u.source] = true
			at := u.at
			if st := stamps[u.source]; st != nil && st.OptOutOccurredAt != nil {
				at = *st.OptOutOccurredAt
			}
			out.OptOuts = append(out.OptOuts, OptOut{Scope: u.source, At: at.UTC(), Via: u.via})
		}
		if sup := lo.FirstOr(f.suppressions[k], nil); sup != nil && out.Suppression == nil {
			out.Suppression = &SuppressionFact{Reason: sup.Reason, At: sup.CreatedAt.UTC()}
		}
		if c := lo.FirstOr(f.confirmations[k], nil); c != nil && out.Confirmation == nil {
			at := c.CreatedAt
			// A Confirmation's stamp is kept on the `everything` source (consentstamps.Confirmation).
			if st := stamps[sendingsource.Everything()]; st != nil && st.ConfirmationOccurredAt != nil {
				at = *st.ConfirmationOccurredAt
			}
			out.Confirmation = &ConfirmationFact{
				Provenance: c.Provenance, At: at.UTC(), Wording: c.Wording, Source: c.Source, Brand: c.Brand,
			}
		}
	}
	slices.SortFunc(out.OptOuts, func(a, b OptOut) int { return cmp.Compare(a.Scope.String(), b.Scope.String()) })
	return out
}
