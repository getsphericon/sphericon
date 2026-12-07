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
	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
)

// HistoryKind is what a fact of a Destination's Consent history is.
type HistoryKind string

// The kinds of a Consent history's facts.
const (
	HistoryConfirmed         HistoryKind = HistoryKind(events.ConsentConfirmed)
	HistoryOptedOut          HistoryKind = HistoryKind(events.ConsentOptedOut)
	HistoryReturned          HistoryKind = HistoryKind(events.ConsentReturned)
	HistorySuppressed        HistoryKind = "suppressed"
	HistorySuppressionLifted HistoryKind = "suppression_lifted"
	HistoryTrackingGranted   HistoryKind = HistoryKind(events.ConsentTrackingGranted)
	HistoryTrackingDenied    HistoryKind = HistoryKind(events.ConsentTrackingDenied)
)

// DestinationHistory is the Consent history of one Destination of the Contact's on a Channel:
// Current when the Contact holds it now, false for an address an Update replaced. Destination is nil
// only on Telegram, for Events of a Telegram user the Contact has no chat with and no row names.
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
	Provenance     *confirmation.Provenance
	// Wording, EvidenceSource and Brand are a Confirmation's evidence; EvidenceSource is where the
	// evidence was gathered, not a Sending source.
	Wording, EvidenceSource, Brand *string
	SendingSource                  *sendingsource.Source
	Via                            *unsubscribe.Via
	Message                        *Message
	SuppressionReason              *suppression.Reason
	TrackingProvenance             *engagementtrackingconsent.Provenance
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
	// occurred; own the Contact's own among them, the Telegram ones' Destination found by
	// telegramUser; telegramUnknown the entries of Telegram Events no Destination could be found for.
	facts           map[destKey][]factEvent
	own             []factEvent
	telegramUnknown []HistoryEntry
	optOuts         map[destKey][]*ent.Unsubscribe
	confirmations   map[destKey][]*ent.Confirmation
	suppressions    map[destKey][]*ent.Suppression
	tracking        map[destKey][]*ent.EngagementTrackingConsent
	stamps          map[destKey][]*ent.ConsentStamp
}

// histories is the Consent history of each Destination the Contact has or had on each Channel
// (ADR 0141): the ones it holds now (current, on Telegram the chat that fares best first) and the
// ones its consent rows or consent Events name. A Destination's facts are read by the Destination,
// not by the Contact, from its consent Events and from the rows no Event stands for: a fact with no
// Event stands on its row; a past opt-out a return removed stands on its Events. A Telegram Event
// names the Contact and the bot, not the Telegram user: it is the one user telegramUser finds, else
// a Destination of its own that names no user.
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
		switch ch {
		case channels.Telegram:
			if len(r.telegramUnknown) > 0 {
				hs = append(hs, DestinationHistory{Entries: sorted(r.telegramUnknown)})
			}
		case channels.Email, channels.SMS:
			// Every Event of theirs names its Destination.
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

// destKey names a Destination on a Channel.
type destKey struct {
	channel     channels.Channel
	destination string
}

// factEvent is a consent Event with what it says.
type factEvent struct {
	event *ent.Event
	fact  events.ConsentFact
}

// readHistory reads the Destinations of the Contact's on each Channel and their consent rows and
// Events; current is each Channel's Destinations it holds now, chats its Telegram chats.
func (m *Module) readHistory(ctx context.Context, s *ent.Scoped, c *ent.Contact, chats []*ent.Binding, current map[channels.Channel][]string) (historyRead, error) {
	r := historyRead{destinations: map[channels.Channel][]held{}, facts: map[destKey][]factEvent{}}
	for _, ch := range channels.All() {
		for _, d := range current[ch] {
			r.add(ch, d, true)
		}
	}
	// The Destinations the Contact's rows name: an opt-out, a Confirmation or a Suppression keeps its
	// Contact (an Engagement tracking consent does not, its Events do).
	if err := r.addRowsOf(ctx, s, c.ID); err != nil {
		return r, err
	}
	// Every consent Event of the Contact's, and every one that names one of its Destinations, whoever's
	// it was: those its rows name, and those its own consent Events name.
	ownEvents := func(column string) *sql.Selector {
		sub := sql.Select(column).From(sql.Table(event.Table))
		events.IsConsentFact()(sub)
		return sub.Where(sql.EQ(sub.C(event.FieldContactID), c.ID))
	}
	all, err := s.Event().Query().
		Where(events.IsConsentFact(), event.Or(
			event.ContactID(c.ID),
			event.EmailIn(destinationsOf(r.destinations[channels.Email])...),
			event.PhoneIn(destinationsOf(r.destinations[channels.SMS])...),
			func(sel *sql.Selector) { sel.Where(sql.In(sel.C(event.FieldEmail), ownEvents(event.FieldEmail))) },
			func(sel *sql.Selector) { sel.Where(sql.In(sel.C(event.FieldPhone), ownEvents(event.FieldPhone))) },
		)).
		Order(ent.Asc(event.FieldOccurredAt), ent.Asc(event.FieldID)).
		All(ctx)
	if err != nil {
		return r, fmt.Errorf("read the consent events: %w", err)
	}
	read := make([]factEvent, 0, len(all))
	for _, e := range all {
		f, ok := events.ConsentFactOf(e)
		if !ok {
			continue
		}
		mine := e.ContactID != nil && *e.ContactID == c.ID
		switch f.Channel {
		case channels.Telegram:
			// A Telegram Event names its Contact and the bot, not the user: another Contact's is not
			// this one's.
			if !mine {
				continue
			}
			f.Destination = telegramUser(f, chats)
			if f.Destination == "" {
				r.telegramUnknown = append(r.telegramUnknown, entryOf(f, e))
				continue
			}
		case channels.Email, channels.SMS:
			// Named by its email or its phone: the Contact's own name its past Destinations.
			if mine {
				r.add(f.Channel, f.Destination, false)
			}
		}
		fe := factEvent{event: e, fact: f}
		read = append(read, fe)
		if mine {
			r.own = append(r.own, fe)
		}
	}
	for i := range read {
		if k := (destKey{read[i].fact.Channel, read[i].fact.Destination}); r.holds(k.channel, k.destination) {
			r.facts[k] = append(r.facts[k], read[i])
		}
	}
	if err := r.readRows(ctx, m.states, s); err != nil {
		return r, err
	}
	return r, nil
}

// add adds dest to the Contact's Destinations on ch, once.
func (r *historyRead) add(ch channels.Channel, dest string, isCurrent bool) {
	if dest == "" || r.holds(ch, dest) {
		return
	}
	r.destinations[ch] = append(r.destinations[ch], held{destination: dest, current: isCurrent})
}

// addRowsOf adds the Destinations the consent rows of the Contact contactID name, reading only the
// Channel and the Destination of each.
func (r *historyRead) addRowsOf(ctx context.Context, s *ent.Scoped, contactID int64) error {
	var optOuts, confirmations, suppressions []namedDestination
	if err := s.Unsubscribe().Query().Where(unsubscribe.ContactID(contactID)).
		Select(unsubscribe.FieldChannel, unsubscribe.FieldDestination).Scan(ctx, &optOuts); err != nil {
		return fmt.Errorf("read the contact's opt-outs: %w", err)
	}
	if err := s.Confirmation().Query().Where(confirmation.ContactID(contactID)).
		Select(confirmation.FieldChannel, confirmation.FieldDestination).Scan(ctx, &confirmations); err != nil {
		return fmt.Errorf("read the contact's confirmations: %w", err)
	}
	if err := s.Suppression().Query().Where(suppression.ContactID(contactID)).
		Select(suppression.FieldChannel, suppression.FieldDestination).Scan(ctx, &suppressions); err != nil {
		return fmt.Errorf("read the contact's suppressions: %w", err)
	}
	for _, d := range slices.Concat(optOuts, confirmations, suppressions) {
		r.add(d.Channel, d.Destination, false)
	}
	return nil
}

// namedDestination is the Destination a consent row names, on its Channel.
type namedDestination struct {
	Channel     channels.Channel `json:"channel"`
	Destination string           `json:"destination"`
}

// holds reports whether dest is one of the Contact's Destinations on ch.
func (r *historyRead) holds(ch channels.Channel, dest string) bool {
	return slices.ContainsFunc(r.destinations[ch], func(h held) bool { return h.destination == dest })
}

// readRows reads the consent rows of the Destinations (eligibility.ConsentRows), the lifted
// Suppressions and the Engagement tracking consents too, by the Destination each is kept for: on sms
// by the number or its hash (destkey).
func (r *historyRead) readRows(ctx context.Context, states *eligibility.Module, s *ent.Scoped) error {
	keys := map[destKey]string{}
	in := eligibility.RowsInput{Keys: map[channels.Channel][]string{}, Lifted: true, Tracking: true}
	for ch, hs := range r.destinations {
		for _, h := range hs {
			for _, k := range destkey.Keys(ch, h.destination) {
				keys[destKey{ch, k}] = h.destination
				in.Keys[ch] = append(in.Keys[ch], k)
			}
		}
	}
	rows, err := states.ConsentRows(ctx, s, in)
	if err != nil {
		return err
	}
	key := func(ch channels.Channel, stored string) destKey { return destKey{ch, keys[destKey{ch, stored}]} }
	r.optOuts = lo.GroupBy(rows.OptOuts, func(optOut *ent.Unsubscribe) destKey { return key(optOut.Channel, optOut.Destination) })
	r.confirmations = lo.GroupBy(rows.Confirmations, func(conf *ent.Confirmation) destKey { return key(conf.Channel, conf.Destination) })
	r.suppressions = lo.GroupBy(rows.Suppressions, func(sup *ent.Suppression) destKey { return key(sup.Channel, sup.Destination) })
	r.tracking = lo.GroupBy(rows.Tracking, func(consent *ent.EngagementTrackingConsent) destKey { return key(consent.Channel, consent.Destination) })
	r.stamps = lo.GroupBy(rows.Stamps, func(st *ent.ConsentStamp) destKey { return key(st.Channel, st.Destination) })
	return nil
}

// optOutEvent is the latest of the Contact's own Events that opted destination out of src on ch;
// nil when none is kept. An observation that changed nothing opted nothing out, and one that names
// its Destination only by the Contact (namesDestination) is no opt-out's.
func (r *historyRead) optOutEvent(ch channels.Channel, destination string, src sendingsource.Source) *ent.Event {
	for i := range slices.Backward(r.own) {
		f := r.own[i].fact
		if f.Channel == ch && f.Kind == events.ConsentOptedOut && !f.ChangedNothing && f.Destination == destination &&
			f.SendingSource != nil && *f.SendingSource == src && namesDestination(f) {
			return r.own[i].event
		}
	}
	return nil
}

// namesDestination reports whether the consent fact f names its own Destination. A Telegram Event
// that names no bot does not: the history places it with the Contact's one user, but the message an
// opt-out answered is only ever its own chat's.
func namesDestination(f events.ConsentFact) bool {
	switch f.Channel {
	case channels.Telegram:
		return f.IntegrationID != 0
	case channels.Email, channels.SMS:
	}
	return true
}

// telegramUser is the Telegram user a Telegram consent Event of the Contact's is about: the one
// user of the Contact's chats with the bot it came through, or of all its chats when it names no
// bot; "" when no one user is, as for a bot the Contact has no chat, or several users' chats, with.
func telegramUser(f events.ConsentFact, chats []*ent.Binding) string {
	users := lo.Uniq(lo.FilterMap(chats, func(b *ent.Binding, _ int) (string, bool) {
		return b.Destination, f.IntegrationID == 0 || b.IntegrationID == f.IntegrationID
	}))
	if len(users) != 1 {
		return ""
	}
	return users[0]
}

// entries is the Consent history of destination on ch in the order its facts occurred: its consent
// Events, and the rows no Event stands for. A row whose Sending source does not read is an error: the
// database's check constraint keeps its kind and its Automation reference together.
func (r *historyRead) entries(ch channels.Channel, destination string) ([]HistoryEntry, error) {
	k := destKey{ch, destination}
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
				Wording: conf.Wording, EvidenceSource: conf.Source, Brand: conf.Brand,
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
			at := consent.UpdatedAt
			if everything != nil && everything.EngagementTrackingOccurredAt != nil {
				at = *everything.EngagementTrackingOccurredAt
			}
			kind := lo.Ternary(consent.State == engagementtrackingconsent.StateGranted, HistoryTrackingGranted, HistoryTrackingDenied)
			out = append(out, HistoryEntry{Kind: kind, OccurredAt: at.UTC(), TrackingProvenance: new(consent.Provenance)})
		}
	}
	return sorted(out), nil
}

// standsOnEvent reports whether the latest opt-out or return of src among facts that changed the
// state is an opt-out: the standing opt-out of src is that Event's.
func standsOnEvent(facts []factEvent, src sendingsource.Source) bool {
	for i := len(facts) - 1; i >= 0; i-- {
		f := &facts[i].fact
		if f.ChangedNothing || f.SendingSource == nil || *f.SendingSource != src {
			continue
		}
		switch f.Kind {
		case events.ConsentOptedOut:
			return true
		case events.ConsentReturned:
			return false
		case events.ConsentConfirmed, events.ConsentTrackingGranted, events.ConsentTrackingDenied:
		}
	}
	return false
}

// kindOf matches a fact that changed the state and is of one of kinds.
func kindOf(kinds ...HistoryKind) func(factEvent) bool {
	return func(fe factEvent) bool {
		return !fe.fact.ChangedNothing && slices.Contains(kinds, HistoryKind(fe.fact.Kind))
	}
}

// entryOf is the Consent history entry of the consent Event e, whose fact f is.
func entryOf(f events.ConsentFact, e *ent.Event) HistoryEntry {
	out := HistoryEntry{Kind: HistoryKind(f.Kind), OccurredAt: e.OccurredAt.UTC(), ChangedNothing: f.ChangedNothing}
	switch f.Kind {
	case events.ConsentConfirmed:
		out.Provenance = known(confirmation.Provenance(f.Provenance), confirmation.ProvenanceValidator)
		out.Wording, out.EvidenceSource, out.Brand = lo.EmptyableToPtr(f.Wording), lo.EmptyableToPtr(f.EvidenceSource), lo.EmptyableToPtr(f.Brand)
	case events.ConsentOptedOut:
		out.SendingSource = f.SendingSource
		out.Via = known(unsubscribe.Via(f.Via), unsubscribe.ViaValidator)
		if !f.ChangedNothing {
			out.Message = messageOf(f.Channel, e)
		}
	case events.ConsentReturned:
		out.SendingSource = f.SendingSource
	case events.ConsentTrackingGranted, events.ConsentTrackingDenied:
		out.TrackingProvenance = known(engagementtrackingconsent.Provenance(f.Provenance), engagementtrackingconsent.ProvenanceValidator)
	}
	return out
}

// known is v, a value an Event's property holds, when it is one its enum has; nil when the Event
// carries none ("") or a value the enum does not have. That is the decision, not an error to pass on:
// an Event is kept whatever its age (ADR 0019) and records what the code of its day wrote, so its
// entry shows the value as not said rather than failing the Contact's whole history.
func known[T ~string](v T, valid func(T) error) *T {
	if err := valid(v); err != nil {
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

// destinationsOf is the Destinations of hs.
func destinationsOf(hs []held) []string {
	return lo.Map(hs, func(h held, _ int) string { return h.destination })
}
