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

// ConsentFactKind is what a consent Event says of its Destination (ConsentFact).
type ConsentFactKind string

// The kinds of a consent Event.
const (
	// ConsentConfirmed is a Confirmation given: marketing.confirmed, sms.confirmed.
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
	// say which, as an email observation that changed nothing does not. SMS and Telegram opt-outs and
	// returns are of everything.
	SendingSource *sendingsource.Source
	// Via is how an opt-out came (one of UnsubscribedBy*); "" where the Event does not say.
	Via string
	// Provenance is a Confirmation's or an Engagement tracking decision's; "" on the other kinds.
	Provenance string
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
	everything := sendingsource.Everything()
	f := ConsentFact{Via: text("via"), Provenance: text("provenance"), IntegrationID: integerOf(e, "integrationId")}
	switch e.Action {
	case systemevent.MarketingConfirmed, systemevent.SmsConfirmed:
		f.Channel, f.Kind = confirmedChannels[e.Action], ConsentConfirmed
		f.Wording, f.EvidenceSource, f.Brand = text("wording"), text("source"), text("brand")
	case systemevent.EmailResubscribed:
		// The return's way is a vocabulary of its own (ResubscribedVia*): the history shows it where it
		// is also an opt-out's way (`api`, the customer's server) and shows none for the others.
		f.Channel, f.Kind = channels.Email, ConsentReturned
		src, err := sendingsource.Of(sendingsource.Kind(text("source")), e.AutomationID)
		if err != nil {
			// email.resubscribed carries the kind alone and names no Automation (a return to
			// everything is the one recorded, ADR 0013): a source it does not say in full is none,
			// as SendingSource allows, rather than a failed read of the whole history.
			break
		}
		f.SendingSource = &src
	case systemevent.TelegramResubscribed:
		f.Channel, f.Kind, f.SendingSource = channels.Telegram, ConsentReturned, &everything
	case systemevent.ContactConsentSuperseded:
		if !f.superseded(text("channel"), text("observation")) {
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
func (f *ConsentFact) superseded(channel, observation string) bool {
	f.ChangedNothing = true
	f.Channel = channels.Channel(channel)
	if !f.Channel.Valid() {
		return false
	}
	// An SMS or Telegram stop or start is of everything; an email one carries no Sending source, so
	// the fact names none.
	var source *sendingsource.Source
	switch f.Channel {
	case channels.SMS, channels.Telegram:
		everything := sendingsource.Everything()
		source = &everything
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
	systemevent.MarketingConfirmed: channels.Email, systemevent.SmsConfirmed: channels.SMS,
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
// when it names none; on sms and Telegram everything.
func optedOutSource(ch channels.Channel, e *ent.Event) *sendingsource.Source {
	switch ch {
	case channels.Email:
		src, ok := UnsubscribedSource(e)
		return lo.Ternary(ok, &src, nil)
	case channels.SMS, channels.Telegram:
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

// ResubscribedViaConfirmation is how an email address returned to everything: by confirming a fresh
// confirmation link (ADR 0013). The Preference page adds its own way when it is built (ADR 0121).
const ResubscribedViaConfirmation = "confirmation"

// ResubscribedViaAPI is how an email address returned to a Sending source its opt-out left: the
// customer's server lifted an opt-out it recorded (ADR 0270).
const ResubscribedViaAPI = "api"
