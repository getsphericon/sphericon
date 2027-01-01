package contactconsent

import (
	"context"
	"fmt"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingconsent"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// HistoryKind is what a fact of a Destination's Consent history is.
type HistoryKind string

// The kinds of a Consent history's facts. A consent Event says any of them but the two of a
// Suppression, which is kept on its row alone.
const (
	// HistoryConfirmed is a Confirmation given: email.confirmed, sms.confirmed.
	HistoryConfirmed HistoryKind = "confirmed"
	// HistoryOptedOut is an opt-out of a Sending source: `<channel>.unsubscribed`, or a stop that
	// changed nothing.
	HistoryOptedOut HistoryKind = "opted_out"
	// HistoryReturned is a return from an opt-out: `<channel>.resubscribed`, or a start that changed
	// nothing.
	HistoryReturned          HistoryKind = "returned"
	HistorySuppressed        HistoryKind = "suppressed"
	HistorySuppressionLifted HistoryKind = "suppression_lifted"
	// HistoryTrackingGranted and HistoryTrackingDenied are an Engagement tracking consent decision.
	HistoryTrackingGranted HistoryKind = "tracking_granted"
	HistoryTrackingDenied  HistoryKind = "tracking_denied"
)

// DestinationHistory is the Consent history of one Destination of the Contact's on a Channel:
// Current when the Contact holds it now, false for an address an Update replaced.
type DestinationHistory struct {
	Destination *string
	Current     bool
	Entries     []HistoryEntry
}

// HistoryEntry is one fact of a Destination's Consent history, at the time it occurred. The fields
// beside Kind are set on the kinds they describe: a Confirmation's provenance and evidence, an
// opt-out's Sending source, way and message (a return's Sending source), a Suppression's reason, an
// Engagement tracking decision's provenance. ChangedNothing marks an observation that occurred
// before the standing state (ADR 0154).
type HistoryEntry struct {
	Kind           HistoryKind
	OccurredAt     time.Time
	ChangedNothing bool
	Provenance     *provenance.Confirmation
	LiftedRefusal  *bool
	// Wording, EvidenceSource and Brand are a Confirmation's evidence; EvidenceSource is where the
	// evidence was gathered, not a Sending source.
	Wording, EvidenceSource, Brand *string
	SendingSource                  *sendingsource.Source
	Via                            *unsubscribevia.Via
	ReturnVia                      string
	Message                        *Message
	SuppressionReason              *suppressionfact.Reason
	TrackingProvenance             *provenance.Tracking
	// Captured marks a Confirmation, a return or a grant given through a Captured message's link (ADR
	// 0058), which counts only for captured sends.
	Captured bool
}

// held is a Destination of the Contact's on a Channel, with whether it holds it now.
type held struct {
	destination string
	current     bool
}

// historyRead is what a Contact's Consent history and its opt-outs' messages are assembled from.
type historyRead struct {
	destinations map[channels.Channel][]held
	// facts are the consent Events read back, by Channel and Destination, in the order they
	// occurred.
	facts         map[eligibility.NamedDestination][]factEvent
	optOuts       map[eligibility.NamedDestination][]*ent.Unsubscribe
	confirmations map[eligibility.NamedDestination][]*ent.Confirmation
	suppressions  map[eligibility.NamedDestination][]*ent.Suppression
	tracking      map[eligibility.NamedDestination][]*ent.EngagementTrackingConsent
	stamps        map[eligibility.NamedDestination][]*ent.ConsentStamp
	// rows are the consent rows of every Destination above, read once.
	rows eligibility.ConsentRows
}

// histories is the Consent history of each Destination the Contact has or had on each Channel
// (ADR 0141): the ones it holds now (current, on Telegram the chat that fares best first) and the
// ones its consent rows or consent Events name. A Destination's facts are read by the Destination,
// not by the Contact, from its consent Events and from the rows no Event stands for: a fact with no
// Event stands on its row; a past opt-out a return removed stands on its Events.
func (r *historyRead) histories() (map[channels.Channel][]DestinationHistory, error) {
	out := map[channels.Channel][]DestinationHistory{}
	for _, ch := range channels.All() {
		var hs []DestinationHistory
		for _, d := range r.destinations[ch] {
			entries, err := r.entries(ch, d.destination)
			if err != nil {
				return nil, err
			}
			if len(entries) == 0 {
				continue
			}
			hs = append(hs, DestinationHistory{Destination: new(d.destination), Current: d.current, Entries: entries})
		}
		// The current Destinations first, in their order; then past ones, the latest fact first.
		slices.SortStableFunc(hs, func(a, b DestinationHistory) int {
			if a.Current != b.Current {
				return lo.Ternary(a.Current, -1, 1)
			}
			if a.Current {
				return 0
			}
			return b.Entries[len(b.Entries)-1].OccurredAt.Compare(a.Entries[len(a.Entries)-1].OccurredAt)
		})
		out[ch] = hs
	}
	return out, nil
}

// factEvent is a consent Event with what it says; mine when it is the Contact's own.
type factEvent struct {
	event *ent.Event
	fact  consentFact
	mine  bool
}

// readHistory reads the Destinations of the Contact's on each Channel and their consent rows and
// Events; current is each Channel's Destinations it holds now. The consent rows are read once: those
// of the Destinations held now, of the ones the Contact's own Events name, and of the ones its own
// rows name, which eligibility.ConsentRows finds itself.
func (m *Module) readHistory(ctx context.Context, s *scoped.Scoped, c *ent.Contact, current map[channels.Channel][]string) (historyRead, error) {
	r := historyRead{destinations: map[channels.Channel][]held{}, facts: map[eligibility.NamedDestination][]factEvent{}}
	for _, ch := range channels.All() {
		for _, d := range current[ch] {
			r.add(ch, d, true)
		}
	}
	// Every consent Event of the Contact's, and every one that names one of its Destinations, whoever's
	// it was: those its rows name, and those its own consent Events name.
	ownEvents := func(column string) *sql.Selector {
		sub := sql.Select(column).From(sql.Table(event.Table))
		isConsentFact()(sub)
		return sub.Where(sql.EQ(sub.C(event.FieldContactID), c.ID))
	}
	all, err := s.Event().Query().
		Where(isConsentFact(), event.Or(
			event.ContactID(c.ID),
			event.EmailIn(emailsOf(r.destinations[channels.Email])...),
			event.PhoneIn(append(destinationsOf(r.destinations[channels.SMS]), destinationsOf(r.destinations[channels.WhatsApp])...)...),
			func(sel *sql.Selector) { sel.Where(sql.In(sel.C(event.FieldEmail), ownEvents(event.FieldEmail))) },
			func(sel *sql.Selector) { sel.Where(sql.In(sel.C(event.FieldPhone), ownEvents(event.FieldPhone))) },
			func(sel *sql.Selector) { sel.Where(namedByRows(sel, c.ID, event.FieldEmail, channels.Email)) },
			func(sel *sql.Selector) { sel.Where(namedByRows(sel, c.ID, event.FieldPhone, channels.SMS)) },
			func(sel *sql.Selector) { sel.Where(namedByRows(sel, c.ID, event.FieldPhone, channels.WhatsApp)) },
		)).
		Order(ent.Asc(event.FieldOccurredAt), ent.Asc(event.FieldID)).
		All(ctx)
	if err != nil {
		return r, fmt.Errorf("read the consent events: %w", err)
	}
	read := make([]factEvent, 0, len(all))
	var ownDestinations []eligibility.NamedDestination
	for _, e := range all {
		f, ok := consentFactOf(e)
		if !ok {
			continue
		}
		// Every Event names its Destination: the Contact's own name its past ones.
		mine := e.ContactID != nil && *e.ContactID == c.ID
		if mine {
			ownDestinations = append(ownDestinations, eligibility.NamedDestination{Channel: f.Channel, Destination: f.Destination})
		}
		read = append(read, factEvent{event: e, fact: f, mine: mine})
	}
	// The rows of every Destination named so far, the Destinations the Contact's rows name too.
	in := eligibility.RowsInput{Keys: map[channels.Channel][]string{}, Lifted: true, Tracking: true, ContactID: c.ID}
	for _, d := range lo.Uniq(slices.Concat(r.pairs(), ownDestinations)) {
		in.Keys[d.Channel] = append(in.Keys[d.Channel], destkey.Keys(d.Channel, d.Destination)...)
	}
	if r.rows, err = m.states.ConsentRows(ctx, s, in); err != nil {
		return r, err
	}
	// The Contact's Destinations: those it holds now, then those its rows name (an opt-out, a
	// Confirmation or a Suppression keeps its Contact; an Engagement tracking consent does not, its
	// Events do), then those its own Events name.
	for _, d := range r.rows.ContactDestinations(c.ID) {
		r.add(d.Channel, d.Destination, false)
	}
	for _, d := range ownDestinations {
		r.add(d.Channel, d.Destination, false)
	}
	for i := range read {
		if k := (eligibility.NamedDestination{Channel: read[i].fact.Channel, Destination: read[i].fact.Destination}); r.holds(k.Channel, k.Destination) {
			r.facts[k] = append(r.facts[k], read[i])
		}
	}
	r.group()
	return r, nil
}

// namedByRows matches the Events whose column (the email or the phone, of ch) holds a Destination
// that an opt-out, a Confirmation or a Suppression of the Contact contactID names.
func namedByRows(sel *sql.Selector, contactID int64, column string, ch channels.Channel) *sql.Predicate {
	return eligibility.NamedByContact(contactID, sel.C(column), func(t *sql.SelectTable) *sql.Predicate {
		return sql.EQ(t.C(unsubscribe.FieldChannel), string(ch))
	})
}

// pairs are the Destinations held so far.
func (r *historyRead) pairs() []eligibility.NamedDestination {
	var out []eligibility.NamedDestination
	for ch, hs := range r.destinations {
		for _, h := range hs {
			out = append(out, eligibility.NamedDestination{Channel: ch, Destination: h.destination})
		}
	}
	return out
}

// add adds dest to the Contact's Destinations on ch, once.
func (r *historyRead) add(ch channels.Channel, dest string, isCurrent bool) {
	if dest == "" || r.holds(ch, dest) {
		return
	}
	r.destinations[ch] = append(r.destinations[ch], held{destination: dest, current: isCurrent})
}

// holds reports whether dest is one of the Contact's Destinations on ch.
func (r *historyRead) holds(ch channels.Channel, dest string) bool {
	return slices.ContainsFunc(r.destinations[ch], func(h held) bool { return h.destination == dest })
}

// group groups the consent rows read by the Destination each is kept for: on sms by the number or
// its hash (destkey).
func (r *historyRead) group() {
	keys := map[eligibility.NamedDestination]string{}
	for ch, hs := range r.destinations {
		for _, h := range hs {
			for _, k := range destkey.Keys(ch, h.destination) {
				keys[eligibility.NamedDestination{Channel: ch, Destination: k}] = h.destination
			}
		}
	}
	rows := r.rows
	key := func(ch channels.Channel, stored string) eligibility.NamedDestination {
		return eligibility.NamedDestination{Channel: ch, Destination: keys[eligibility.NamedDestination{Channel: ch, Destination: stored}]}
	}
	r.optOuts = lo.GroupBy(rows.OptOuts, func(optOut *ent.Unsubscribe) eligibility.NamedDestination {
		return key(optOut.Channel, optOut.Destination)
	})
	r.confirmations = lo.GroupBy(rows.Confirmations, func(conf *ent.Confirmation) eligibility.NamedDestination { return key(conf.Channel, conf.Destination) })
	r.suppressions = lo.GroupBy(rows.Suppressions, func(sup *ent.Suppression) eligibility.NamedDestination { return key(sup.Channel, sup.Destination) })
	r.tracking = lo.GroupBy(rows.Tracking, func(consent *ent.EngagementTrackingConsent) eligibility.NamedDestination {
		return key(consent.Channel, consent.Destination)
	})
	r.stamps = lo.GroupBy(rows.Stamps, func(st *ent.ConsentStamp) eligibility.NamedDestination { return key(st.Channel, st.Destination) })
}

// optOutEvent is the latest of the Contact's own Events that opted destination out of src on ch;
// nil when none is kept. An observation that changed nothing opted nothing out.
func (r *historyRead) optOutEvent(ch channels.Channel, destination string, src sendingsource.Source) *ent.Event {
	facts := r.facts[eligibility.NamedDestination{Channel: ch, Destination: destination}]
	for i := range slices.Backward(facts) {
		fe := &facts[i]
		f := &fe.fact
		if fe.mine && f.Kind == HistoryOptedOut && !f.ChangedNothing && f.SendingSource != nil && *f.SendingSource == src {
			return fe.event
		}
	}
	return nil
}

// entries is the Consent history of destination on ch in the order its facts occurred: its consent
// Events, and the rows no Event stands for. A row whose Sending source does not read is an error: the
// database's check constraint keeps its kind and its Automation reference together.
func (r *historyRead) entries(ch channels.Channel, destination string) ([]HistoryEntry, error) {
	k := eligibility.NamedDestination{Channel: ch, Destination: destination}
	facts := r.facts[k]
	out := make([]HistoryEntry, 0, len(facts))
	for i := range facts {
		out = append(out, entryOf(facts[i].fact, facts[i].event))
	}
	stamps, err := eligibility.StampsBySource(r.stamps[k])
	if err != nil {
		return nil, err
	}
	// An opt-out that stands with no Event of it after its latest return stands on its row.
	for _, optOut := range r.optOuts[k] {
		src, err := unsubscribes.SourceOf(optOut)
		if err != nil {
			return nil, fmt.Errorf("read the sending source of opt-out %d: %w", optOut.ID, err)
		}
		if standsOnEvent(facts, src) {
			continue
		}
		out = append(out, HistoryEntry{
			Kind: HistoryOptedOut, OccurredAt: eligibility.OptedOutAt(src, optOut.CreatedAt, stamps), SendingSource: &src, Via: optOut.Via,
		})
	}
	// A Confirmation no Event proves stands on its row.
	confirmedByEvent := slices.ContainsFunc(facts, kindOf(HistoryConfirmed))
	if !confirmedByEvent {
		for _, conf := range r.confirmations[k] {
			out = append(out, HistoryEntry{
				Kind: HistoryConfirmed, OccurredAt: eligibility.ConfirmedAt(conf.CreatedAt, stamps), Provenance: new(conf.Provenance),
				Wording: conf.Wording, EvidenceSource: conf.Source, Brand: conf.Brand, Captured: conf.Captured,
			})
		}
	}
	// A Suppression is a fact of delivery, kept on its row alone: when it was made and lifted.
	for _, sup := range r.suppressions[k] {
		out = append(out, HistoryEntry{Kind: HistorySuppressed, OccurredAt: sup.CreatedAt.UTC(), SuppressionReason: new(sup.Reason)})
		if sup.LiftedAt != nil {
			out = append(out, HistoryEntry{Kind: HistorySuppressionLifted, OccurredAt: sup.LiftedAt.UTC(), SuppressionReason: new(sup.Reason)})
		}
	}
	// An Engagement tracking consent no Event records stands on its row; the stamp of everything holds
	// when the decision occurred.
	decidedByEvent := slices.ContainsFunc(facts, kindOf(HistoryTrackingGranted, HistoryTrackingDenied))
	if !decidedByEvent {
		everything := stamps[sendingsource.Everything()]
		for _, consent := range r.tracking[k] {
			at := consentstamps.OccurredAt(everything, consentstamps.EngagementTracking, consent.UpdatedAt)
			kind := lo.Ternary(consent.State == trackingconsent.Granted, HistoryTrackingGranted, HistoryTrackingDenied)
			out = append(out, HistoryEntry{Kind: kind, OccurredAt: at.UTC(), TrackingProvenance: new(consent.Provenance), Captured: consent.CapturedGrant && consent.State == trackingconsent.Granted})
		}
	}
	return sorted(out), nil
}

// standsOnEvent reports whether the latest opt-out or return of src among facts that changed the
// state is an opt-out: the standing opt-out of src is that Event's.
func standsOnEvent(facts []factEvent, src sendingsource.Source) bool {
	for i := len(facts) - 1; i >= 0; i-- {
		f := &facts[i].fact
		// A captured return leaves the opt-out standing.
		if f.ChangedNothing || f.Captured || f.SendingSource == nil || *f.SendingSource != src {
			continue
		}
		switch f.Kind {
		case HistoryOptedOut:
			return true
		case HistoryReturned:
			return false
		case HistoryConfirmed, HistorySuppressed, HistorySuppressionLifted, HistoryTrackingGranted, HistoryTrackingDenied:
		}
	}
	return false
}

// kindOf matches a fact that changed the state and is of one of kinds.
func kindOf(kinds ...HistoryKind) func(factEvent) bool {
	return func(fe factEvent) bool {
		return !fe.fact.ChangedNothing && slices.Contains(kinds, fe.fact.Kind)
	}
}

// entryOf is the Consent history entry of the consent Event e, whose fact f is.
func entryOf(f consentFact, e *ent.Event) HistoryEntry {
	out := HistoryEntry{Kind: f.Kind, OccurredAt: e.OccurredAt.UTC(), ChangedNothing: f.ChangedNothing, Captured: f.Captured}
	switch f.Kind {
	case HistoryConfirmed:
		out.Provenance = known(f.Provenance, confirmation.ProvenanceValidator)
		out.LiftedRefusal = f.LiftedRefusal
		out.Wording, out.EvidenceSource, out.Brand = lo.EmptyableToPtr(f.Wording), lo.EmptyableToPtr(f.EvidenceSource), lo.EmptyableToPtr(f.Brand)
	case HistoryOptedOut:
		out.SendingSource = f.SendingSource
		out.Via = known(f.Via, unsubscribe.ViaValidator)
		if !f.ChangedNothing {
			out.Message = messageOf(f.Channel, e)
		}
	case HistoryReturned:
		out.SendingSource = f.SendingSource
		out.ReturnVia = f.Via
		// Also keep the shared API origin in the opt-out field for existing readers.
		out.Via = known(f.Via, unsubscribe.ViaValidator)
	case HistoryTrackingGranted, HistoryTrackingDenied:
		out.TrackingProvenance = known(f.Provenance, engagementtrackingconsent.ProvenanceValidator)
	case HistorySuppressed, HistorySuppressionLifted:
		// No consent Event says these.
	}
	return out
}

// known is v, a value an Event's property holds, when it is one its enum has; nil when the Event
// carries none ("") or a value the enum does not have. That is the decision, not an error to pass on:
// an Event is kept whatever its age (ADR 0215) and records what the code of its day wrote, so its
// entry shows the value as not said rather than failing the Contact's whole history.
func known[T ~string](s string, valid func(T) error) *T {
	v, ok := closedset.ParseValid(s, valid)
	if !ok {
		return nil
	}
	return &v
}

// sorted is entries in the order they occurred; facts of the same moment keep the order they were
// read in (Events by id, then rows).
func sorted(entries []HistoryEntry) []HistoryEntry {
	slices.SortStableFunc(entries, func(a, b HistoryEntry) int { return a.OccurredAt.Compare(b.OccurredAt) })
	return entries
}

// emailsOf is the email Destinations of hs; one that is no address names no Event.
func emailsOf(hs []held) []emailaddress.Address {
	return lo.FilterMap(hs, func(h held, _ int) (emailaddress.Address, bool) {
		address, err := emailaddress.Parse(h.destination)
		return address, err == nil
	})
}

// destinationsOf is the Destinations of hs.
func destinationsOf(hs []held) []string {
	return lo.Map(hs, func(h held, _ int) string { return h.destination })
}
