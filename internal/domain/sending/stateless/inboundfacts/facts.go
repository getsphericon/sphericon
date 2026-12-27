// Package inboundfacts is the stateless half of the Inbound adapters' seam (ADR 0254, ADR 0312): the
// closed set of three facts every adapter returns (Delivery notices, Inbound messages and
// Reachability changes), the limits and the validation they all go through, and the Result a
// request yields. An adapter parses and verifies one provider's callbacks and reads no meaning into
// a fact: what a fact means is the core's, per Channel
// (internal/domain/sending/callbackinterpretation). The Adapter port and the registry stay in
// internal/domain/sending/inbound.
package inboundfacts

import (
	"errors"
	"net/http"
	"time"

	kernelchannels "github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/smsrefusal"
)

// Limits on what one request may make an adapter do.
const (
	// MaxBodyBytes is the largest request body an adapter parses.
	MaxBodyBytes = 1 << 20
	// MaxFacts is the most facts (of every kind together) one request may yield.
	// Provider cap on facts per request; not in the contract.
	MaxFacts = 5000
)

// The ways a request is refused. A caller answers 4xx for ErrUnauthentic, ErrMalformed and ErrNoHook: the
// request is the provider's to fix, a retry would not change it. ErrUnavailable and ErrUnreadable are ours:
// 5xx.
var (
	// ErrUnauthentic: the request did not come from the provider for this Integration.
	ErrUnauthentic = errors.New("inbound: request is not authentic")
	// ErrMalformed: the body is not what the adapter reads (not JSON, not form-encoded), or is over
	// the limit.
	ErrMalformed = errors.New("inbound: request is malformed")
	// ErrUnreadable: the request was verified, yet the adapter could not read it into valid facts.
	ErrUnreadable = errors.New("inbound: request could not be read")
	// ErrUnavailable: the request could not be verified because something on our side failed (the
	// signing certificate could not be fetched). It says nothing about the request, so a caller
	// answers 5xx and the provider retries.
	ErrUnavailable = errors.New("inbound: verification is unavailable")
	// ErrNoHook: nothing of a live Workspace receives callbacks at this address. A Workspace in its
	// deletion window takes no new data (ADR 0043).
	ErrNoHook = errors.New("inbound: no hook at this key")
)

// Callback is one request to an Ingest hook (ADR 0037), `/hooks/{key}` of an Integration or `/hooks/connections/{key}` of a
// Connection.
type Callback struct {
	// Key is the secret of the hook's address: it belongs to one Integration or Connection.
	Key string
	// URL carries the public origin and the original escaped path and query.
	URL    string
	Method string
	Header http.Header
	Body   []byte
}

// Kind of a Delivery notice.
type Kind string

const (
	Bounce    Kind = "bounce"
	Complaint Kind = "complaint"
	Delivery  Kind = "delivery"
	Delay     Kind = "delay"
	Drop      Kind = "drop"
	// Undelivered: the message did not reach the person, on a Channel other than email (an SMS the
	// carrier could not deliver, ADR 0079). Email says bounced instead.
	Undelivered Kind = "undelivered"
	// Read: the person read the message, on a Channel that reports it (WhatsApp, ADR 0079).
	Read Kind = "read"
)

// MaxReasonChars caps a notice's provider reason, in characters.
// Cap of the reason an email delivery Event keeps; not in the contract.
const MaxReasonChars = 500

// DeliveryNotice is the normalized shape of a delivery result, one of the facts an Inbound adapter
// produces. The core interprets the result for Suppression and deliverability rates.
type DeliveryNotice struct {
	// ObservedAt carries the first intake time across late reconciliation.
	ObservedAt time.Time `json:"observed_at,omitzero"`
	// ID is the provider's event id; with Destination it dedupes a redelivery.
	ID string `json:"id"`
	// Channel is the Channel of the message the notice is about: email when the adapter names
	// none.
	Channel Channel `json:"channel"`
	// Destination is where the message went: on email the normalized (trimmed, lower-cased)
	// address, on another Channel the trimmed value the provider sent (a phone number, as the
	// provider wrote it; the core normalizes it).
	Destination string `json:"destination"`
	Kind        Kind   `json:"kind"`
	// Hard is meaningful for a bounce only: a soft bounce is the temporary kind.
	Hard bool `json:"hard"`
	// SendingDomain is the lower-cased domain the message was sent from, "" when unknown.
	SendingDomain string `json:"sending_domain,omitempty"`
	// MessageID is the provider's id of the message the notice is about, "" when the
	// provider returns none: it links the notice to its Outbound message.
	MessageID string `json:"message_id,omitempty"`
	// Reason is the provider's short explanation of a bounce, delay, drop or undelivered, capped at
	// MaxReasonChars characters.
	Reason string `json:"reason,omitempty"`
	// StatusCode is the RFC 3463 enhanced status code supplied by the adapter.
	StatusCode string `json:"status_code,omitempty"`
	// TestSend marks a notice whose provider echoed the origin of a Test send.
	TestSend bool `json:"test_send,omitzero"`
	// Status is the provider's own word for the state it reports, ""
	// when it sends none: kept as it came, so the core's reading of it loses nothing.
	Status string `json:"status,omitempty"`
	// ErrorCode is the provider's error code for a failure, "" when none.
	ErrorCode string `json:"error_code,omitempty"`
	// SMSRefusal is the normalized classification of an undelivered SMS report.
	SMSRefusal smsrefusal.Refusal `json:"sms_refusal,omitempty"`
	// WhatsAppRefusal is whom the refusal of an undelivered WhatsApp message concerns, "" when its
	// Provider says nothing of that: the person, who stopped marketing and is opted out (ADR 0077),
	// or the account or the number, which holds (ADR 0079).
	WhatsAppRefusal WhatsAppRefusal `json:"whatsapp_refusal,omitempty"`
	// UserID is the person's WhatsApp user id, the second key of the number (ADR 0155), "" when the
	// report names none: a failed status of a message sent to a number has none.
	UserID string `json:"user_id,omitempty"`
}

// WhatsAppRefusal is a messaging.WhatsAppRefusal as a report keeps it: this package may not import
// the infrastructure that names them.
type WhatsAppRefusal string

// Channel is the Channel an Inbound message came in on: one of the Channels of ADR 0074.
type Channel string

// SMSChannel is the Channel of a notice about a text message.
const SMSChannel Channel = "sms"

// TelegramChannel is the Channel of a message to a Telegram bot.
const TelegramChannel Channel = "telegram"

// WhatsAppChannel is the Channel of a WhatsApp message.
const WhatsAppChannel Channel = "whatsapp"

// ChannelOf is the Inbound Channel of a Channel sphericon builds.
func ChannelOf(c kernelchannels.Channel) Channel {
	switch c {
	case kernelchannels.Email:
		return EmailChannel
	case kernelchannels.SMS:
		return SMSChannel
	case kernelchannels.Telegram:
		return TelegramChannel
	case kernelchannels.WhatsApp:
		return WhatsAppChannel
	}
	panic("inbound: unknown Channel " + string(c))
}

// channels are the Channels of ADR 0074. A Channel sphericon does not build yet is still read
// here: the Ingest hook drops a message whose Channel is not its Integration's.
// The Channels sphericon builds are the kernel's; the others are named here until they are built.
var channels = []Channel{
	EmailChannel, SMSChannel, WhatsAppChannel, TelegramChannel,
	"web_push", "mobile_push",
}

// Limits of an Inbound message's free text. Longer values are cut, not refused: the person
// wrote them, and refusing would have the provider redeliver the request forever.
const (
	// MaxTextChars caps an Inbound message's text, in characters (Telegram's message limit).
	// Cap of the text an Inbound adapter reads from an inbound message; not in the contract.
	MaxTextChars = 4096
	// MaxPayloadChars caps the payload of a pressed button, in characters.
	// Cap of a button payload an Inbound adapter reads; not in the contract.
	MaxPayloadChars = 1024
)

// InboundMessage is what a person sent on a Channel, as the Inbound adapter parsed it (ADR 0076): a text
// they wrote or the payload of a button they pressed. What it means (a `/start` token, a STOP
// keyword) is read by the core, per Channel, never by the adapter.
type InboundMessage struct {
	// ID is the provider's event id: the core keys its deduplication on it (with the Channel and
	// the Integration), since a provider redelivers what it was not sure was received.
	ID      string  `json:"id"`
	Channel Channel `json:"channel"`
	// Destination is the address the message came from, trimmed: on Telegram the user id.
	Destination string `json:"destination"`
	// Country is the country the provider says the sender is in (ISO 3166-1 alpha-2), where it
	// says one: a phone number written without its country code is read with it.
	Country string `json:"country,omitempty"`
	// ChatID is the chat the message came in, where the Channel has one: a reply goes there.
	ChatID string `json:"chat_id,omitempty"`
	// Text is what the person wrote, as written, cut at MaxTextChars characters.
	Text string `json:"text,omitempty"`
	// Payload is the payload of a pressed button, cut at MaxPayloadChars characters.
	Payload string `json:"payload,omitempty"`
	// MessageID is the provider's id of the message: of the one pressed on, for a button.
	MessageID string `json:"message_id,omitempty"`
	// OptedOut says the provider itself took this text as the person's opt-out, by a keyword set there:
	// the core records it whatever the text says.
	OptedOut bool `json:"opted_out,omitzero"`
	// CallbackID is the provider's id of the button press, which the provider wants answered
	// (Telegram's callback query id, for answerCallbackQuery): "" for a written message.
	CallbackID string `json:"callback_id,omitempty"`
	// OccurredAt is when the provider says the person sent the message, zero when it says
	// nothing (a button press on Telegram, an SMS reply): a consent observation is
	// ordered by it, else by when it was received (ADR 0154).
	OccurredAt time.Time `json:"occurred_at,omitzero"`
	// MarketingPreference is the person's choice about marketing made in the Channel's own control,
	// which comes with no text; empty for a message.
	MarketingPreference MarketingPreference `json:"marketing_preference,omitempty"`
	// UserID is the person's WhatsApp user id (ADR 0155), "" on another Channel. A message with one
	// may have no Destination: WhatsApp withholds the number. On a change of identifiers it is the
	// new id, and Destination the number the person had before.
	UserID string `json:"user_id,omitempty"`
	// IdentityChange says the message is WhatsApp announcing that the person has other identifiers,
	// not something they sent; nil for a message.
	IdentityChange *IdentityChange `json:"identity_change,omitempty"`
}

// IdentityChange is what the identifiers of a person were and became (ADR 0155).
type IdentityChange struct {
	PreviousUserID string `json:"previous_user_id"`
	// NewDestination is the number the person has now, "" when WhatsApp did not tell it.
	NewDestination string `json:"new_destination,omitempty"`
}

// MarketingPreference is a choice to stop or resume marketing (ADR 0077).
type MarketingPreference string

const (
	MarketingStop   MarketingPreference = "stop"
	MarketingResume MarketingPreference = "resume"
)

// Unreachability is why a Destination can no longer be reached.
type Unreachability string

const (
	// Blocked: the person blocked the sender (a bot), and may unblock it.
	Blocked Unreachability = "blocked"
	// Deactivated: the person's account is gone.
	Deactivated Unreachability = "deactivated"
)

// ReachabilityChange is a provider saying on its own that a Destination can or can no longer be
// reached (ADR 0076). Reason is set exactly when it can no longer be.
type ReachabilityChange struct {
	// ID is the provider's event id, as on an Inbound message.
	ID          string         `json:"id"`
	Destination string         `json:"destination"`
	Reachable   bool           `json:"reachable"`
	Reason      Unreachability `json:"reason,omitempty"`
	// OccurredAt is as an Inbound message's.
	OccurredAt time.Time `json:"occurred_at,omitzero"`
}

// ActionKind is something the caller performs for the engine.
type ActionKind string

// ActionConfirm means fetch URL to confirm a subscription (SNS).
const ActionConfirm ActionKind = "confirm"

// Action is a side effect the engine asks of its caller, which performs it through the
// SSRF-guarded client.
type Action struct {
	Kind ActionKind
	URL  string
}

// Result of a verified request: the facts it carried, each kind in the order the adapter
// returned it, and the action asked of the caller.
type Result struct {
	Notices             []DeliveryNotice
	InboundMessages     []InboundMessage
	ReachabilityChanges []ReachabilityChange
	Action              *Action
	// Answer is what the provider gets back for the request, when it expects more than a status
	// (a challenge, an acknowledgement).
	Answer *Answer
	// SignedNonce is the one-time value the provider signed in place of the body, as its adapter names it, empty when
	// its signature covers the body: the request's facts are taken only from the first body it came with.
	SignedNonce string
	// Incomplete says a part of a verified request could not be read and is missing from the facts.
	// The request is answered as accepted, since the Provider would send the same body again.
	Incomplete bool
}

// Answer is the body the hook answers a provider's callback with.
type Answer struct {
	StatusCode  int
	Body        []byte
	ContentType string
}

// Empty reports whether the request carried no fact.
func (r Result) Empty() bool {
	return len(r.Notices) == 0 && len(r.InboundMessages) == 0 && len(r.ReachabilityChanges) == 0
}
