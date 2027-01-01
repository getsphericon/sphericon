package events

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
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
	// ResubscribedViaAccount is a return when a User of the Instance agrees to the operator's
	// mailings again in their account settings (ADR 0231).
	ResubscribedViaAccount = "account"
)
