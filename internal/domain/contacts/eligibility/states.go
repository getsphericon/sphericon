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
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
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
	// StateNotVerified is an email address that is no Verified address, in a Workspace that requires one
	// (ADR 0428).
	StateNotVerified State = "not_verified"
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
	Via   *unsubscribevia.Via
	// ReturnedByCapture says the person returned through a Captured message's link (ADR 0058): the
	// opt-out stands all the same for every send that delivers outside.
	ReturnedByCapture bool
}

// SuppressionFact is the Suppression standing on a Destination: its reason and when it was made.
type SuppressionFact struct {
	Reason suppressionfact.Reason
	At     time.Time
}

// ConfirmationFact is the Confirmation a Destination holds: how it was obtained, when it was
// given (ADR 0154), which its consent stamp keeps, else when it was recorded, and the evidence an
// imported one carries (nil on one that carries none).
type ConfirmationFact struct {
	Provenance             provenance.Confirmation
	At                     time.Time
	Wording, Source, Brand *string
	// Captured says it was given through a Captured message's link (ADR 0058) and counts only for
	// captured sends: the Channel's State does not count it.
	Captured bool
}

// ChannelState is a Contact's standing on one Channel: its Destination there ("" for none, with
// StateNone), its State, and what stands behind it, each read whatever the State is: a suppressed
// Destination still lists the scopes it opted out of.
type ChannelState struct {
	Destination string
	State       State
	// OptOuts are the scopes the Destination opted out of, ordered by scope.
	OptOuts []OptOut
	// OptedOutBy is the opt-out that puts the Destination in StateOptedOut: of everything, which the
	// layers test first, else of every Broadcast; nil in every other State.
	OptedOutBy   *OptOut
	Suppression  *SuppressionFact
	Confirmation *ConfirmationFact
}

// ContactStates is a Contact's standing on each Channel of consent: email at its address, sms at
// its phone, Telegram at its Bindings. ChannelStates keys every Channel, StateNone on one the Contact
// has no Destination on.
type ContactStates map[channels.Channel]ChannelState

// broadcastMode is the mode a Channel state is decided in: a Broadcast's.
var broadcastMode = Marketing(sendingsource.Broadcasts())

// ChannelStates reads the standing of each of contacts on email, sms, WhatsApp and Telegram, keyed by
// Contact id: one entry per Contact given, StateNone on a Channel it has no Destination on. The
// State is Send eligibility's for a Broadcast, the one expression StateIn tests (stateOf), selected
// from the same layers a Check and an Audience read, so none of them disagree; the opt-outs,
// Suppression and Confirmation beside it are the rows those layers match (on sms by the number or its
// hash). The read is set-based: its queries are as many for a page of thousands as for one Contact.
// On Telegram a Contact is reached at each of its Bindings, and its Destination and state are those
// of the Binding that fares best.
func (m *Module) ChannelStates(ctx context.Context, s *scoped.Scoped, contacts []*ent.Contact) (map[int64]ContactStates, error) {
	sel, err := m.Select(ctx, s, contacts)
	if err != nil {
		return nil, err
	}
	rows, err := m.ConsentRows(ctx, s, RowsInput{Keys: sel.Keys()})
	if err != nil {
		return nil, err
	}
	return sel.StatesFrom(rows, contacts)
}

// Selected is the Destination and the State of each of a set of Contacts on each Channel as the
// layers select them, before the consent rows behind them are read: ChannelStates in two steps, for a
// caller that reads more rows than the states' own (ConsentRows) and derives the states from them.
type Selected struct {
	rows []contactRow
}

// Select selects the Destination and the State of each of contacts on email, sms, WhatsApp and Telegram, in
// one query. On Telegram both are those of the Binding that fares best.
func (m *Module) Select(ctx context.Context, s *scoped.Scoped, contacts []*ent.Contact) (Selected, error) {
	if len(contacts) == 0 {
		return Selected{}, nil
	}
	rows, err := contactStates(ctx, s, lo.Map(contacts, func(c *ent.Contact, _ int) int64 { return c.ID }))
	if err != nil {
		return Selected{}, err
	}
	return Selected{rows: rows}, nil
}

// Destinations is the Destination of the Contact on each Channel it has one on.
func (sel Selected) Destinations(contactID int64) map[channels.Channel]string {
	out := map[channels.Channel]string{}
	for _, r := range sel.rows {
		if r.ContactID != contactID {
			continue
		}
		for ch, sr := range r.byChannel() {
			out[ch] = sr.Destination
		}
	}
	return out
}

// Keys are the keys the rows behind the selected Destinations are kept by (destkey), what
// ConsentRows reads them by.
func (sel Selected) Keys() map[channels.Channel][]string {
	dests := map[channels.Channel][]string{}
	for _, r := range sel.rows {
		for ch, sr := range r.byChannel() {
			dests[ch] = append(dests[ch], destkey.Keys(ch, sr.Destination)...)
		}
	}
	return dests
}

// StatesFrom is the standing of each of contacts, keyed by Contact id, as ChannelStates reads it,
// with the rows behind each Destination taken from rows: the ones ConsentRows read for keys that
// include Keys. A Suppression lifted is no Suppression that stands.
func (sel Selected) StatesFrom(rows ConsentRows, contacts []*ent.Contact) (map[int64]ContactStates, error) {
	f, err := factsOf(rows)
	if err != nil {
		return nil, err
	}
	return byContact[ContactStates](contacts, sel.rows, ChannelState{State: StateNone}, f.state), nil
}

// byContact keys what of reads of each row by its Contact and Channel: every one of contacts on
// every Channel, none where it has no Destination.
func byContact[M ~map[channels.Channel]T, T any](contacts []*ent.Contact, rows []contactRow, none T, of func(channels.Channel, stateRow) T) map[int64]M {
	out := make(map[int64]M, len(contacts))
	for _, c := range contacts {
		out[c.ID] = M{}
		for _, ch := range channels.All() {
			out[c.ID][ch] = none
		}
	}
	for _, r := range rows {
		for ch, sr := range r.byChannel() {
			out[r.ContactID][ch] = of(ch, sr)
		}
	}
	return out
}

// States reads the State of each of contacts on email, sms, WhatsApp and Telegram, keyed by Contact id, as
// ChannelStates does but without the rows behind it, in one query: what a list of Contacts shows.
func (m *Module) States(ctx context.Context, s *scoped.Scoped, contacts []*ent.Contact) (map[int64]map[channels.Channel]State, error) {
	sel, err := m.Select(ctx, s, contacts)
	if err != nil {
		return nil, err
	}
	return byContact[map[channels.Channel]State](contacts, sel.rows, StateNone, func(_ channels.Channel, r stateRow) State { return r.State }), nil
}

// stateRow is one Destination of a Contact with the State the layers select for it.
type stateRow struct {
	Destination string
	State       State
}

// contactRow is a Contact's Destination and State on each Channel, as stateOf selects them: a nil
// Destination is none on its Channel.
type contactRow struct {
	ContactID     int64   `sql:"contact_id"`
	Email         *string `sql:"email"`
	EmailState    State   `sql:"email_state"`
	Phone         *string `sql:"phone"`
	SMSState      State   `sql:"sms_state"`
	WhatsAppState State   `sql:"whatsapp_state"`
	Telegram      *string `sql:"telegram"`
	TelegramState State   `sql:"telegram_state"`
}

// byChannel is the row's Destination and State on each Channel it has a Destination on.
func (r contactRow) byChannel() map[channels.Channel]stateRow {
	out := map[channels.Channel]stateRow{}
	for ch, d := range map[channels.Channel]struct {
		dest  *string
		state State
	}{
		channels.Email:    {r.Email, r.EmailState},
		channels.SMS:      {r.Phone, r.SMSState},
		channels.WhatsApp: {r.Phone, r.WhatsAppState},
		channels.Telegram: {r.Telegram, r.TelegramState},
	} {
		if d.dest != nil {
			out[ch] = stateRow{Destination: *d.dest, State: d.state}
		}
	}
	return out
}

// contactStates reads each Contact's Destination and State on email, sms, WhatsApp and Telegram, in one query.
// On Telegram both come from the one Binding that fares best (bestBinding's order), joined once.
func contactStates(ctx context.Context, s *scoped.Scoped, ids []int64) ([]contactRow, error) {
	var rows []contactRow
	err := s.Contact().Query().
		Where(contact.IDIn(ids...)).
		Modify(func(sel *sql.Selector) {
			best := bestBindings(sel.Dialect(), ids).As("best")
			sel.LeftJoin(best).On(sel.C(contact.FieldID), best.C(entbinding.FieldContactID))
			sel.Select(
				sql.As(sel.C(contact.FieldID), "contact_id"),
				sql.As(sel.C(contact.FieldEmail), "email"),
				sql.As(sel.C(contact.FieldPhone), "phone"),
				sql.As(best.C(entbinding.FieldDestination), "telegram"),
			)
			// raw sql: the State is the CASE StateIn tests (stateOf), selected as a column; ent has no
			// conditional expression.
			sel.AppendSelectExprAs(sql.ExprFunc(stateOf(sel, channels.Email)), "email_state")
			// raw sql: as above, on sms.
			sel.AppendSelectExprAs(sql.ExprFunc(stateOf(sel, channels.SMS)), "sms_state")
			// raw sql: as above, on whatsapp.
			sel.AppendSelectExprAs(sql.ExprFunc(stateOf(sel, channels.WhatsApp)), "whatsapp_state")
			// raw sql: the best Binding's State, none for a Contact without one, as stateOf writes it.
			sel.AppendSelectExprAs(sql.ExprFunc(func(b *sql.Builder) {
				b.WriteString("COALESCE(").WriteString(best.C(bindingStateColumn)).WriteString(", ").Arg(string(StateNone)).WriteString(")")
			}), "telegram_state")
		}).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("channel states: %w", err)
	}
	return rows, nil
}

// bestBindings selects, for each of the Contacts ids, its Telegram Binding that fares best with its
// State, in bestBinding's order: each Binding's State is evaluated once.
func bestBindings(dialect string, ids []int64) *sql.Selector {
	states := bindingStates(dialect, func(t *sql.SelectTable) *sql.Predicate {
		return sql.In(t.C(entbinding.FieldContactID), lo.ToAnySlice(ids)...)
	}).As("states")
	contactID := states.C(entbinding.FieldContactID)
	best := sql.Dialect(dialect).Select().From(states)
	// raw sql: PostgreSQL DISTINCT ON keeps the first Binding of each Contact in the order below.
	best.SelectExpr(sql.ExprFunc(func(b *sql.Builder) {
		b.WriteString("DISTINCT ON (").WriteString(contactID).WriteString(") ").WriteString(contactID)
	}))
	best.AppendSelect(states.C(entbinding.FieldDestination), states.C(bindingStateColumn))
	return best.OrderBy(contactID).OrderExprFunc(byRank(states.C(bindingStateColumn))).OrderBy(states.C(entbinding.FieldID))
}

// facts are the rows behind the Destinations' states, by the key each is kept by.
type facts struct {
	optOuts       map[NamedDestination][]optOutRow
	suppressions  map[NamedDestination][]*ent.Suppression
	confirmations map[NamedDestination][]*ent.Confirmation
	// stamps are the consent stamps of the opt-outs and the Confirmations, by their stored key and
	// Sending source.
	stamps map[NamedDestination]map[sendingsource.Source]*ent.ConsentStamp
}

// optOutRow is an opt-out with its Sending source read back.
type optOutRow struct {
	source   sendingsource.Source
	at       time.Time
	via      *unsubscribevia.Via
	returned bool
}

// factsOf is the consent rows of the Destinations' states by the key each is kept by.
func factsOf(rows ConsentRows) (facts, error) {
	keyOf := func(ch channels.Channel, d string) NamedDestination { return NamedDestination{ch, d} }
	f := facts{
		optOuts: map[NamedDestination][]optOutRow{},
		// Only a Suppression that stands: the rows may hold the lifted ones too.
		suppressions:  lo.GroupBy(lo.Filter(rows.Suppressions, func(u *ent.Suppression, _ int) bool { return u.LiftedAt == nil }), func(u *ent.Suppression) NamedDestination { return keyOf(u.Channel, u.Destination) }),
		confirmations: lo.GroupBy(rows.Confirmations, func(u *ent.Confirmation) NamedDestination { return keyOf(u.Channel, u.Destination) }),
		stamps:        map[NamedDestination]map[sendingsource.Source]*ent.ConsentStamp{},
	}
	for _, u := range rows.OptOuts {
		src, err := unsubscribes.SourceOf(u)
		if err != nil {
			return facts{}, fmt.Errorf("channel states' opt-out %d: %w", u.ID, err)
		}
		k := keyOf(u.Channel, u.Destination)
		f.optOuts[k] = append(f.optOuts[k], optOutRow{source: src, at: u.CreatedAt, via: u.Via, returned: u.ReturnedByCapture})
	}
	for k, stamps := range lo.GroupBy(rows.Stamps, func(st *ent.ConsentStamp) NamedDestination { return keyOf(st.Channel, st.Destination) }) {
		bySource, err := StampsBySource(stamps)
		if err != nil {
			return facts{}, err
		}
		f.stamps[k] = bySource
	}
	return f, nil
}

// keys are the keys a Destination's rows may be kept by, as the layers match them (destkey).
func keys(channel channels.Channel, destination string) []NamedDestination {
	return lo.Map(destkey.Keys(channel, destination), func(d string, _ int) NamedDestination { return NamedDestination{channel, d} })
}

// state is the ChannelState of the Destination r, with its rows.
func (f facts) state(channel channels.Channel, r stateRow) ChannelState {
	out := ChannelState{Destination: r.Destination, State: r.State}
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
			out.OptOuts = append(out.OptOuts, OptOut{Scope: u.source, At: OptedOutAt(u.source, u.at, stamps), Via: u.via, ReturnedByCapture: u.returned})
		}
		if sup := lo.FirstOr(f.suppressions[k], nil); sup != nil && out.Suppression == nil {
			out.Suppression = &SuppressionFact{Reason: sup.Reason, At: sup.CreatedAt.UTC()}
		}
		if c := lo.FirstOr(f.confirmations[k], nil); c != nil && out.Confirmation == nil {
			out.Confirmation = &ConfirmationFact{
				Provenance: c.Provenance, At: ConfirmedAt(c.CreatedAt, stamps), Wording: c.Wording, Source: c.Source, Brand: c.Brand,
				Captured: c.Captured,
			}
		}
	}
	slices.SortFunc(out.OptOuts, func(a, b OptOut) int { return cmp.Compare(a.Scope.String(), b.Scope.String()) })
	if out.State == StateOptedOut {
		for _, scope := range []sendingsource.Source{sendingsource.Everything(), broadcastMode.Source()} {
			if o, ok := lo.Find(out.OptOuts, func(o OptOut) bool { return o.Scope == scope }); ok {
				out.OptedOutBy = &o
				break
			}
		}
	}
	return out
}
