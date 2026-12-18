package events

import (
	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// DestinationProperty is the property of a Telegram consent Event that holds the Telegram user id it
// is of, the way an sms Event's phone column holds the number.
const DestinationProperty = "destination"

// OptOutScopeProperty holds a Telegram stop's scope, separately from its originating message.
const OptOutScopeProperty = "scope"

// TelegramOptOutScope reads the explicit scope. Telegram stops recorded without a scope covered
// the entire channel.
func TelegramOptOutScope(text string) sendingsource.Source {
	source, err := sendingsource.Parse(text)
	if err != nil {
		return sendingsource.Everything()
	}
	return source
}

// ConsentFactKind is what a consent Event says of its Destination (ConsentFact).
type ConsentFactKind string

// The kinds of a consent Event.
const (
	// ConsentConfirmed is a Confirmation given: email.confirmed, sms.confirmed.
	ConsentConfirmed ConsentFactKind = "confirmed"
	// ConsentOptedOut is an opt-out of a Sending source: `<channel>.unsubscribed`, or a stop that
	// changed nothing.
	ConsentOptedOut ConsentFactKind = "opted_out"
	// ConsentReturned is a return from an opt-out: `<channel>.resubscribed`, or a start that changed
	// nothing.
	ConsentReturned ConsentFactKind = "returned"
	// ConsentTrackingGranted and ConsentTrackingDenied are an Engagement tracking consent decision.
	ConsentTrackingGranted ConsentFactKind = "tracking_granted"
	ConsentTrackingDenied  ConsentFactKind = "tracking_denied"
)

// IsConsentFact selects the consent Events (systemevent.ConsentFactActions) by the text of
// systemevent.ConsentFactPredicate, the one the partial indexes on their email and phone are
// declared with, so a read of a Destination's consent Events can always use them.
func IsConsentFact() predicate.Event {
	return predicate.Event(func(s *sql.Selector) {
		// raw sql: the text of the partial indexes' WHERE, so the planner can use them; an ent
		// predicate binds the actions as parameters, which a cached generic plan cannot match to it.
		s.Where(sql.P(func(b *sql.Builder) { b.WriteString(systemevent.ConsentFactPredicate) }))
	})
}

// ConsentFact is a consent Event read back: its Channel, what it says, and the Destination it names
// there, the Event's email on email, its phone on sms and its Telegram user id on Telegram
// (DestinationProperty). IntegrationID names the bot a Telegram Event came through, when it says. An
// Event's email column is not its Channel's on sms and Telegram (it is the Contact's address), so the
// Channel decides which is read.
type ConsentFact struct {
	Channel     channels.Channel
	Kind        ConsentFactKind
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
}

// ConsentFactOf reads the consent Event e (one of systemevent.ConsentFactActions); false for any
// other Event and for an observation that changed nothing whose Channel or observation it cannot
// read.
func ConsentFactOf(e *ent.Event) (ConsentFact, bool) {
	text := func(key string) string {
		v, _ := textOf(e, key)
		return v
	}
	f := ConsentFact{Via: text("via"), Provenance: text("provenance"), IntegrationID: integerOf(e, "integrationId")}
	switch e.Action {
	case systemevent.EmailConfirmed, systemevent.SmsConfirmed:
		f.Channel, f.Kind = confirmedChannels[e.Action], ConsentConfirmed
		f.Wording, f.EvidenceSource, f.Brand = text("wording"), text("source"), text("brand")
		if lifted, ok := e.Properties["liftedRefusal"].(bool); ok {
			f.LiftedRefusal = &lifted
		}
	case systemevent.EmailResubscribed, systemevent.TelegramResubscribed:
		f.Channel, f.Kind = channels.Email, ConsentReturned
		if e.Action == systemevent.TelegramResubscribed {
			f.Channel = channels.Telegram
		}
		src, err := sourceOf(e, text("source"))
		if err == nil {
			f.SendingSource = &src
		}
	case systemevent.ContactConsentSuperseded:
		if !f.superseded(text("channel"), text("observation"), text(OptOutScopeProperty)) {
			return ConsentFact{}, false
		}
	default:
		ch, kind, ok := actionFact(e.Action)
		if !ok {
			return ConsentFact{}, false
		}
		f.Channel, f.Kind = ch, kind
		if kind == ConsentOptedOut {
			f.SendingSource = optedOutSource(ch, e)
		}
	}
	switch f.Channel {
	case channels.Email:
		f.Destination = lo.FromPtr(e.Email).String()
	case channels.SMS:
		f.Destination = lo.FromPtr(e.Phone)
	case channels.Telegram:
		f.Destination = text(DestinationProperty)
	}
	return f, true
}

// superseded fills the fact of an observation that changed nothing (ConsentSuperseded) from its
// Channel and observation; false when either is not one it knows.
func (f *ConsentFact) superseded(channel, observation, scope string) bool {
	f.ChangedNothing = true
	f.Channel = channels.Channel(channel)
	if !f.Channel.Valid() {
		return false
	}
	// SMS covers everything. Telegram stops can record a narrower scope, and an email
	// observation that changed nothing names no source.
	var source *sendingsource.Source
	switch f.Channel {
	case channels.SMS:
		source = new(sendingsource.Everything())
	case channels.Telegram:
		source = new(TelegramOptOutScope(scope))
	case channels.Email:
	}
	switch observation {
	case ObservationStop:
		f.Kind, f.SendingSource = ConsentOptedOut, source
	case ObservationStart:
		f.Kind, f.SendingSource = ConsentReturned, source
	case ObservationTrackingDenied:
		f.Kind = ConsentTrackingDenied
	case ObservationTrackingGranted:
		f.Kind = ConsentTrackingGranted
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
func actionFact(action string) (channels.Channel, ConsentFactKind, bool) {
	for kind, actions := range map[ConsentFactKind]map[channels.Channel]string{
		ConsentOptedOut:        systemevent.UnsubscribedActions,
		ConsentTrackingGranted: systemevent.EngagementTrackingGrantedActions,
		ConsentTrackingDenied:  systemevent.EngagementTrackingDeniedActions,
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
		src, ok := UnsubscribedSource(e)
		return lo.Ternary(ok, &src, nil)
	case channels.Telegram:
		text, _ := textOf(e, OptOutScopeProperty)
		return new(TelegramOptOutScope(text))
	case channels.SMS:
	}
	everything := sendingsource.Everything()
	return &everything
}

// integerOf is the Event's property key as an integer, a JSON number however it was decoded; 0
// when it is absent.
func integerOf(e *ent.Event, key string) int64 {
	switch v := e.Properties[key].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	}
	return 0
}

// The ways a Consent observation went (contactevents.ConsentSuperseded.Observation).
const (
	// ObservationStop stopped consent: a STOP, a block, a button, a link, a refused send.
	ObservationStop = "stop"
	// ObservationStart gave it again: a START, an unblock, a bot started.
	ObservationStart = "start"
	// ObservationTrackingDenied refused Engagement tracking consent, ObservationTrackingGranted
	// gave it (ADR 0120).
	ObservationTrackingDenied  = "tracking_denied"
	ObservationTrackingGranted = "tracking_granted"
)

const (
	// ResubscribedViaConfirmation is a return through a fresh confirmation link (ADR 0013).
	ResubscribedViaConfirmation = "confirmation"
	// ResubscribedViaPage is a return through the Preference page (ADR 0121).
	ResubscribedViaPage = "page"
	// ResubscribedViaAPI is a return when the customer's server lifts an opt-out it recorded (ADR 0270).
	ResubscribedViaAPI = "api"
)
