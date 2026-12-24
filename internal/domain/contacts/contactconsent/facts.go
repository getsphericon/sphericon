package contactconsent

import (
	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// What a consent Event says of its Destination, read back from the Events the bus stores: the
// Consent history's facts (ADR 0141). The bus stores the Events and reads their properties
// (events.UnsubscribedSource, events.ResubscribedSource); what each one means for a Destination's
// consent is this module's.

// isConsentFact selects the consent Events (systemevent.ConsentFactActions) by the text of
// systemevent.ConsentFactPredicate, the one the partial indexes on their email and phone are
// declared with, so a read of a Destination's consent Events can always use them.
func isConsentFact() predicate.Event {
	return predicate.Event(func(s *sql.Selector) {
		// raw sql: the text of the partial indexes' WHERE, so the planner can use them; an ent
		// predicate binds the actions as parameters, which a cached generic plan cannot match to it.
		s.Where(sql.P(func(b *sql.Builder) { b.WriteString(systemevent.ConsentFactPredicate) }))
	})
}

// consentFact is a consent Event read back: its Channel, what it says, and the Destination it names
// there, the Event's email on email, its phone on sms and its Telegram user id on Telegram
// (events.DestinationProperty). IntegrationID names the bot a Telegram Event came through, when it
// says. An Event's email column is not its Channel's on sms and Telegram (it is the Contact's
// address), so the Channel decides which is read.
type consentFact struct {
	Channel     channels.Channel
	Kind        HistoryKind
	Destination string
	// ChangedNothing marks an observation that occurred before the standing state
	// (contact.consent_superseded, ADR 0154).
	ChangedNothing bool
	// SendingSource is what an opt-out left or a return came back to; nil where the Event does not
	// say which. Channel-wide stops and returns name everything.
	SendingSource *sendingsource.Source
	// Via is how the opt-out or return was recorded, when the Event says.
	Via string
	// Provenance is a Confirmation's or an Engagement tracking decision's; "" on the other kinds.
	Provenance string
	// LiftedRefusal records whether a keyword proof also lifted an SMS opt-out.
	LiftedRefusal *bool
	// Wording, EvidenceSource and Brand are a Confirmation's evidence, "" where it carries none.
	Wording, EvidenceSource, Brand string
	IntegrationID                  int64
	// Captured marks a fact recorded through a Captured message's link (ADR 0058).
	Captured bool
}

// consentFactOf reads the consent Event e (one of systemevent.ConsentFactActions); false for any
// other Event and for an observation that changed nothing whose Channel or observation it cannot
// read.
func consentFactOf(e *ent.Event) (consentFact, bool) {
	text := func(key string) string {
		v, _ := e.Properties[key].(string)
		return v
	}
	f := consentFact{Via: text("via"), Provenance: text("provenance"), IntegrationID: events.IntegrationOf(e)}
	f.Captured = e.Captured
	switch e.Action {
	case systemevent.EmailConfirmed, systemevent.SmsConfirmed:
		f.Channel, f.Kind = confirmedChannels[e.Action], HistoryConfirmed
		f.Wording, f.EvidenceSource, f.Brand = text("wording"), text("source"), text("brand")
		if lifted, ok := e.Properties["liftedRefusal"].(bool); ok {
			f.LiftedRefusal = &lifted
		}
	case systemevent.EmailResubscribed, systemevent.TelegramResubscribed:
		f.Channel, f.Kind = channels.Email, HistoryReturned
		if e.Action == systemevent.TelegramResubscribed {
			f.Channel = channels.Telegram
		}
		if src, ok := events.ResubscribedSource(e); ok {
			f.SendingSource = &src
		}
	case systemevent.ContactConsentSuperseded:
		if !f.superseded(text("channel"), text("observation"), text(events.OptOutScopeProperty)) {
			return consentFact{}, false
		}
	default:
		ch, kind, ok := actionFact(e.Action)
		if !ok {
			return consentFact{}, false
		}
		f.Channel, f.Kind = ch, kind
		if kind == HistoryOptedOut {
			f.SendingSource = optedOutSource(ch, e)
		}
	}
	switch f.Channel {
	case channels.Email:
		f.Destination = lo.FromPtr(e.Email).String()
	case channels.SMS:
		f.Destination = lo.FromPtr(e.Phone)
	case channels.Telegram:
		f.Destination = text(events.DestinationProperty)
	}
	return f, true
}

// superseded fills the fact of an observation that changed nothing (ConsentSuperseded) from its
// Channel and observation; false when either is not one it knows.
func (f *consentFact) superseded(channel, observation, scope string) bool {
	f.ChangedNothing = true
	ch, ok := channels.Parse(channel)
	if !ok {
		return false
	}
	f.Channel = ch
	// SMS covers everything. Telegram stops can record a narrower scope, and an email
	// observation that changed nothing names no source.
	var source *sendingsource.Source
	switch f.Channel {
	case channels.SMS:
		source = new(sendingsource.Everything())
	case channels.Telegram:
		source = new(events.TelegramOptOutScope(scope))
	case channels.Email:
	}
	switch observation {
	case events.ObservationStop:
		f.Kind, f.SendingSource = HistoryOptedOut, source
	case events.ObservationStart:
		f.Kind, f.SendingSource = HistoryReturned, source
	case events.ObservationTrackingDenied:
		f.Kind = HistoryTrackingDenied
	case events.ObservationTrackingGranted:
		f.Kind = HistoryTrackingGranted
	default:
		return false
	}
	return true
}

// confirmedChannels is the Channel of each Confirmation Event's action.
var confirmedChannels = map[string]channels.Channel{
	systemevent.EmailConfirmed: channels.Email, systemevent.SmsConfirmed: channels.SMS,
}

// actionFact is the Channel and the kind of an opt-out's or an Engagement tracking decision's
// action, each kept by Channel.
func actionFact(action string) (channels.Channel, HistoryKind, bool) {
	for kind, actions := range map[HistoryKind]map[channels.Channel]string{
		HistoryOptedOut:        systemevent.UnsubscribedActions,
		HistoryTrackingGranted: systemevent.EngagementTrackingGrantedActions,
		HistoryTrackingDenied:  systemevent.EngagementTrackingDeniedActions,
	} {
		for ch, a := range actions {
			if a == action {
				return ch, kind, true
			}
		}
	}
	return "", "", false
}

// optedOutSource is the Sending source an opt-out Event of ch left: on email the one it names, nil
// when it names none, on SMS everything, and on Telegram the recorded scope.
func optedOutSource(ch channels.Channel, e *ent.Event) *sendingsource.Source {
	switch ch {
	case channels.Email:
		src, ok := events.UnsubscribedSource(e)
		return lo.Ternary(ok, &src, nil)
	case channels.Telegram:
		scope, _ := e.Properties[events.OptOutScopeProperty].(string)
		return new(events.TelegramOptOutScope(scope))
	case channels.SMS:
	}
	everything := sendingsource.Everything()
	return &everything
}
