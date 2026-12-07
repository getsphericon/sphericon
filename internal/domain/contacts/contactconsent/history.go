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
	"github.com/getsphericon/sphericon/ent/consentstamp"
	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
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

// historyOf reads the Consent history of each Destination the Contact has or had on each Channel
// (ADR 0141): the ones it holds now (current, on Telegram the chat that fares best first) and the
// ones its consent rows or consent Events name; chats are the Contact's Telegram chats. A
// Destination's facts are read by the Destination, not by the Contact, from its consent Events and
// from the rows no Event stands for: a fact with no Event stands on its row; a past opt-out a return
// removed stands on its Events. A Telegram Event names the Contact and the bot, not the Telegram
// user: it is the user of the Contact's chat with that bot, else the Contact's first Telegram
// Destination, else a Destination of its own that names no user.
func historyOf(ctx context.Context, s *ent.Scoped, c *ent.Contact, chats []*ent.Binding, current map[channels.Channel][]string) (map[channels.Channel][]DestinationHistory, error) {
	r, err := readHistory(ctx, s, c, chats, current)
	if err != nil {
		return nil, err
	}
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

// historyRead is what a Contact's Consent history is assembled from.
type historyRead struct {
	destinations map[channels.Channel][]held
	// facts are the consent Events read back, by Channel and Destination, in the order they
	// occurred; telegramUnknown the entries of Telegram Events no Destination could be found for.
	facts           map[destKey][]factEvent
	telegramUnknown []HistoryEntry
	optOuts         map[destKey][]*ent.Unsubscribe
	confirmations   map[destKey][]*ent.Confirmation
	suppressions    map[destKey][]*ent.Suppression
	tracking        map[destKey][]*ent.EngagementTrackingConsent
	stamps          map[destKey][]*ent.ConsentStamp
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
// Events.
func readHistory(ctx context.Context, s *ent.Scoped, c *ent.Contact, chats []*ent.Binding, current map[channels.Channel][]string) (historyRead, error) {
	r := historyRead{destinations: map[channels.Channel][]held{}, facts: map[destKey][]factEvent{}}
	add := func(ch channels.Channel, dest string, isCurrent bool) {
		if dest == "" || r.holds(ch, dest) {
			return
		}
		r.destinations[ch] = append(r.destinations[ch], held{destination: dest, current: isCurrent})
	}
	for _, ch := range channels.All() {
		for _, d := range current[ch] {
			add(ch, d, true)
		}
	}
	// The Destinations the Contact's rows name: an opt-out, a Confirmation or a Suppression keeps its
	// Contact (an Engagement tracking consent does not, its Events do).
	ownOptOuts, err := s.Unsubscribe().Query().Where(unsubscribe.ContactID(c.ID)).All(ctx)
	if err != nil {
		return r, fmt.Errorf("read the contact's opt-outs: %w", err)
	}
	ownConfirmations, err := s.Confirmation().Query().Where(confirmation.ContactID(c.ID)).All(ctx)
	if err != nil {
		return r, fmt.Errorf("read the contact's confirmations: %w", err)
	}
	ownSuppressions, err := s.Suppression().Query().Where(suppression.ContactID(c.ID)).All(ctx)
	if err != nil {
		return r, fmt.Errorf("read the contact's suppressions: %w", err)
	}
	for _, optOut := range ownOptOuts {
		add(optOut.Channel, optOut.Destination, false)
	}
	for _, conf := range ownConfirmations {
		add(conf.Channel, conf.Destination, false)
	}
	for _, sup := range ownSuppressions {
		add(sup.Channel, sup.Destination, false)
	}
	// The Destinations the Contact's consent Events name.
	ownEvents, err := s.Event().Query().
		Where(event.ContactID(c.ID), events.IsConsentFact()).
		All(ctx)
	if err != nil {
		return r, fmt.Errorf("read the contact's consent events: %w", err)
	}
	for _, e := range ownEvents {
		if f, ok := events.ConsentFactOf(e); ok {
			add(f.Channel, f.Destination, false)
		}
	}
	// Every consent Event that names one of the Destinations, whoever's it was, and the Contact's own
	// Telegram ones, which name no Telegram user.
	all, err := s.Event().Query().
		Where(events.IsConsentFact(), event.Or(
			event.ContactID(c.ID),
			event.EmailIn(destinationsOf(r.destinations[channels.Email])...),
			event.PhoneIn(destinationsOf(r.destinations[channels.SMS])...),
		)).
		Order(ent.Asc(event.FieldOccurredAt), ent.Asc(event.FieldID)).
		All(ctx)
	if err != nil {
		return r, fmt.Errorf("read the destinations' consent events: %w", err)
	}
	// The Telegram user of each of the Contact's chats, by the bot it is with.
	bots := lo.SliceToMap(chats, func(b *ent.Binding) (int64, string) { return b.IntegrationID, b.Destination })
	telegram := destinationsOf(r.destinations[channels.Telegram])
	for _, e := range all {
		f, ok := events.ConsentFactOf(e)
		if !ok {
			continue
		}
		switch f.Channel {
		case channels.Telegram:
			if e.ContactID == nil || *e.ContactID != c.ID {
				continue
			}
			// A Telegram Event names its Contact and the bot: its Telegram user is the one of the
			// Contact's chat with that bot, else the Contact's first Telegram Destination.
			f.Destination = lo.CoalesceOrEmpty(bots[f.IntegrationID], lo.FirstOrEmpty(telegram))
			if f.Destination == "" {
				r.telegramUnknown = append(r.telegramUnknown, entryOf(f, e))
				continue
			}
		case channels.Email, channels.SMS:
			// Named by its email or its phone.
		}
		k := destKey{f.Channel, f.Destination}
		if !r.holds(f.Channel, f.Destination) {
			continue
		}
		r.facts[k] = append(r.facts[k], factEvent{event: e, fact: f})
	}
	if err := r.readRows(ctx, s); err != nil {
		return r, err
	}
	return r, nil
}

// holds reports whether dest is one of the Contact's Destinations on ch.
func (r *historyRead) holds(ch channels.Channel, dest string) bool {
	return slices.ContainsFunc(r.destinations[ch], func(h held) bool { return h.destination == dest })
}

// keys are the keys each Destination's rows may be kept by (destkey): on sms the number and its
// hash, mapped back to the Destination.
func (r *historyRead) keys() map[destKey]string {
	out := map[destKey]string{}
	for ch, hs := range r.destinations {
		for _, h := range hs {
			for _, k := range destkey.Keys(ch, h.destination) {
				out[destKey{ch, k}] = h.destination
			}
		}
	}
	return out
}

// readRows reads the consent rows of the Destinations, by the Destination each is kept for.
func (r *historyRead) readRows(ctx context.Context, s *ent.Scoped) error {
	keys := r.keys()
	if len(keys) == 0 {
		return nil
	}
	of := func(sel *sql.Selector) {
		ps := make([]*sql.Predicate, 0, len(keys))
		for k := range keys {
			ps = append(ps, sql.And(
				sql.EQ(sel.C(unsubscribe.FieldChannel), string(k.channel)),
				sql.EQ(sel.C(unsubscribe.FieldDestination), k.destination),
			))
		}
		sel.Where(sql.Or(ps...))
	}
	key := func(ch channels.Channel, stored string) destKey { return destKey{ch, keys[destKey{ch, stored}]} }
	optOuts, err := s.Unsubscribe().Query().Where(predicate.Unsubscribe(of)).Order(ent.Asc(unsubscribe.FieldID)).All(ctx)
	if err != nil {
		return fmt.Errorf("read the destinations' opt-outs: %w", err)
	}
	r.optOuts = lo.GroupBy(optOuts, func(optOut *ent.Unsubscribe) destKey { return key(optOut.Channel, optOut.Destination) })
	confirmations, err := s.Confirmation().Query().Where(predicate.Confirmation(of)).Order(ent.Asc(confirmation.FieldID)).All(ctx)
	if err != nil {
		return fmt.Errorf("read the destinations' confirmations: %w", err)
	}
	r.confirmations = lo.GroupBy(confirmations, func(conf *ent.Confirmation) destKey { return key(conf.Channel, conf.Destination) })
	suppressions, err := s.Suppression().Query().Where(predicate.Suppression(of)).Order(ent.Asc(suppression.FieldID)).All(ctx)
	if err != nil {
		return fmt.Errorf("read the destinations' suppressions: %w", err)
	}
	r.suppressions = lo.GroupBy(suppressions, func(sup *ent.Suppression) destKey { return key(sup.Channel, sup.Destination) })
	tracking, err := s.EngagementTrackingConsent().Query().Where(predicate.EngagementTrackingConsent(of)).All(ctx)
	if err != nil {
		return fmt.Errorf("read the destinations' tracking consents: %w", err)
	}
	r.tracking = lo.GroupBy(tracking, func(consent *ent.EngagementTrackingConsent) destKey { return key(consent.Channel, consent.Destination) })
	stamps, err := s.ConsentStamp().Query().Where(predicate.ConsentStamp(of)).Order(ent.Asc(consentstamp.FieldID)).All(ctx)
	if err != nil {
		return fmt.Errorf("read the destinations' consent stamps: %w", err)
	}
	r.stamps = lo.GroupBy(stamps, func(st *ent.ConsentStamp) destKey { return key(st.Channel, st.Destination) })
	return nil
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
	stamps, err := stampsBySource(r.stamps[k])
	if err != nil {
		return nil, err
	}
	// The stamp of everything holds when a Confirmation and an Engagement tracking decision occurred.
	everything := stamps[sendingsource.Everything()]
	// An opt-out that stands with no Event of it after its latest return stands on its row.
	for _, optOut := range r.optOuts[k] {
		src, err := sendingsource.Of(optOut.SendingSource, optOut.AutomationID)
		if err != nil {
			return nil, fmt.Errorf("read the sending source of opt-out %d: %w", optOut.ID, err)
		}
		if standsOnEvent(facts, src) {
			continue
		}
		at := optOut.CreatedAt
		st := stamps[src]
		if st != nil && st.OptOutOccurredAt != nil {
			at = *st.OptOutOccurredAt
		}
		out = append(out, HistoryEntry{Kind: HistoryOptedOut, OccurredAt: at.UTC(), SendingSource: &src, Via: optOut.Via})
	}
	// A Confirmation no Event proves stands on its row.
	confirmedByEvent := slices.ContainsFunc(facts, kindOf(HistoryConfirmed))
	if !confirmedByEvent {
		for _, conf := range r.confirmations[k] {
			at := conf.CreatedAt
			if everything != nil && everything.ConfirmationOccurredAt != nil {
				at = *everything.ConfirmationOccurredAt
			}
			out = append(out, HistoryEntry{
				Kind: HistoryConfirmed, OccurredAt: at.UTC(), Provenance: new(conf.Provenance),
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
	// An Engagement tracking consent no Event records stands on its row.
	decidedByEvent := slices.ContainsFunc(facts, kindOf(HistoryTrackingGranted, HistoryTrackingDenied))
	if !decidedByEvent {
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

// stampsBySource is the consent stamps of a Destination by their Sending source, the first of each
// in the order they were read.
func stampsBySource(stamps []*ent.ConsentStamp) (map[sendingsource.Source]*ent.ConsentStamp, error) {
	out := make(map[sendingsource.Source]*ent.ConsentStamp, len(stamps))
	for _, st := range stamps {
		src, err := sendingsource.Of(st.SendingSource, st.AutomationID)
		if err != nil {
			return nil, fmt.Errorf("read the sending source of consent stamp %d: %w", st.ID, err)
		}
		if _, ok := out[src]; !ok {
			out[src] = st
		}
	}
	return out, nil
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
