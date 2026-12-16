package messaging

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/messaging/smstranslator"
)

// SMSSender sends from the sender configured on a Workspace's SMS Integration.
type SMSSender interface {
	// Send hands one text to the provider, from the configured sender.
	Send(ctx context.Context, msg SMSMessage) (SMSSent, error)
}

// SMSAccount is an account the app can query and point at an Ingest hook.
type SMSAccount interface {
	SMSSender
	// Sender reads the configured sender with the credentials: a read the provider answers only
	// for credentials it accepts, so it checks them too. Credentials it refuses are an error
	// wrapping ErrSMSUnauthorized; a sender the account does not have, ErrSMSSenderNotFound.
	Sender(ctx context.Context) (SMSFrom, error)
	// PointCallbacks points the sender's inbound messages, and the status callbacks where the
	// provider keeps them on the sender, at url. It reports false, with no error, when the provider
	// keeps no callback on this kind of sender or the credentials may not change it: the address is
	// then given to the provider some other way (with each message, or by hand).
	PointCallbacks(ctx context.Context, from SMSFrom, url string) (bool, error)
}

// SMSMessage is one text to one number: the number in E.164, the text as it goes out, and where
// the provider posts the message's delivery reports (the Integration's Ingest hook). The provider
// receives production identity and deadline when the route uses them; a Test send has neither.
type SMSMessage struct {
	To                string
	Body              string
	StatusCallback    string
	OutboundMessageID int64
	LatestDeliveryAt  *time.Time
}

// SMSSent is what the provider answers to an accepted message: its id of the message, enough on
// its own to find it again (Twilio's message SID).
type SMSSent struct {
	ID string
}

// SMSFromKind is what a message goes out from.
type SMSFromKind string

const (
	// SMSFromNumber is a phone number of the account, in E.164.
	SMSFromNumber SMSFromKind = "number"
	// SMSFromAlphanumeric is an alphanumeric sender ID: one-way, no reply reaches it.
	SMSFromAlphanumeric SMSFromKind = "alphanumeric"
	// SMSFromMessagingService is a Messaging Service of the account, which picks the number.
	SMSFromMessagingService SMSFromKind = "messagingService"
)

// SMSFrom is the sender as the provider knows it: its kind and the provider's id of it (a number's
// or a Messaging Service's SID; empty for an alphanumeric sender ID).
type SMSFrom struct {
	Kind SMSFromKind
	SID  string
}

// ErrSMSUnavailable means the request did not reach the SMS translator.
var ErrSMSUnavailable = errors.New("could not reach the SMS translator")

// ErrSMSUnauthorized means the provider does not accept the credentials: wrong, revoked, or of a
// closed account.
var ErrSMSUnauthorized = errors.New("sms: the provider does not accept the credentials")

// ErrSMSSenderNotFound means the account has no such sender.
var ErrSMSSenderNotFound = errors.New("sms: the account has no such sender")

// SMSRefusal is whom a refusal of the provider concerns (ADR 0079), as the provider's adapter reads
// its error code: the send path takes its course from it and never reads a provider's codes.
type SMSRefusal string

const (
	// SMSRefusalAccount concerns the account: the credentials, an account that is not active, a
	// sender the account cannot use. Every send through the Integration would get it.
	SMSRefusalAccount SMSRefusal = SMSRefusal(smstranslator.SmsTranslatorRefusalReasonAccount)
	// SMSRefusalRate is a rate signal: too many calls, a full queue. A later send gets past it.
	SMSRefusalRate SMSRefusal = SMSRefusal(smstranslator.SmsTranslatorRefusalReasonRate)
	// SMSRefusalDestination concerns the number alone: invalid, or not reachable from the sender.
	SMSRefusalDestination SMSRefusal = SMSRefusal(smstranslator.SmsTranslatorRefusalReasonDestination)
	// SMSRefusalOptedOut says the person stopped the sender's messages at the provider (texted STOP
	// to it there): the number's Channel-wide opt-out (ADR 0077), and the message is Skipped.
	SMSRefusalOptedOut SMSRefusal = SMSRefusal(smstranslator.SmsTranslatorRefusalReasonOptedOut)
	// SMSRefusalDeadNumber says the number reaches no handset: it does not exist or is not a mobile
	// number. It is suppressed like a hard bounce.
	SMSRefusalDeadNumber SMSRefusal = SMSRefusal(smstranslator.SmsTranslatorRefusalReasonDeadNumber)
	// SMSRefusalContent means the provider refused the text for its content.
	SMSRefusalContent SMSRefusal = SMSRefusal(smstranslator.SmsTranslatorRefusalReasonContent)
	// SMSRefusalAmbiguous tells nothing of whom it concerns (an unknown code): it
	// is recorded on the message only, so a transient problem never suppresses a real person.
	SMSRefusalAmbiguous SMSRefusal = SMSRefusal(smstranslator.SmsTranslatorRefusalReasonAmbiguous)
	// SMSRefusalTransient is a failure of the provider itself (a 5xx), which a retry may get past.
	SMSRefusalTransient SMSRefusal = SMSRefusal(smstranslator.SmsTranslatorRefusalReasonTransient)
)

// NormalizeSMSRefusal interprets the shared SMS refusal vocabulary. An empty reason
// stays empty so a report without a classification can use the provider's own code.
func NormalizeSMSRefusal(reason SMSRefusal) SMSRefusal {
	switch reason {
	case "", SMSRefusalAccount, SMSRefusalRate, SMSRefusalTransient, SMSRefusalDestination,
		SMSRefusalOptedOut, SMSRefusalDeadNumber, SMSRefusalContent, SMSRefusalAmbiguous:
		return reason
	default:
		return SMSRefusalAmbiguous
	}
}

// SMSError is a refusal of the provider's API: the HTTP status, the provider's error code, its
// message in its own words, and whom the refusal concerns as the provider's adapter reads the code.
type SMSError struct {
	Status       int
	Code         int
	ProviderCode string
	Message      string
	Refusal      SMSRefusal
}

// Reason is the refusal as a message records it: the provider's words and its code.
func (e *SMSError) Reason() string {
	if e.ProviderCode != "" {
		return fmt.Sprintf("%s (error %s)", e.Message, e.ProviderCode)
	}
	if e.Code == 0 {
		return e.Message
	}
	return fmt.Sprintf("%s (error %d)", e.Message, e.Code)
}

func (e *SMSError) Error() string {
	if e.ProviderCode != "" {
		return fmt.Sprintf("sms: %d (code %s) %s", e.Status, e.ProviderCode, e.Message)
	}
	return fmt.Sprintf("sms: %d (code %d) %s", e.Status, e.Code, e.Message)
}

// Is makes a 401 match ErrSMSUnauthorized and a 404 ErrSMSSenderNotFound.
func (e *SMSError) Is(target error) bool {
	switch target {
	case ErrSMSUnauthorized:
		return e.Status == 401
	case ErrSMSSenderNotFound:
		return e.Status == 404
	}
	return false
}
