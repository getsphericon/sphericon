package messaging

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/libs/sms"
)

// SMSMaxLength is the longest text the app sends over any SMS Provider, in characters as
// sms.Measure counts them: 1,600 in GSM-7 and 700 in UCS-2, the maximum length of a concatenated
// message (https://www.twilio.com/docs/glossary/what-sms-character-limit). A GSM-7 extension
// character counts two and a UCS-2 character beyond the BMP two UTF-16 code units, as they are
// encoded, so a text within the limit always goes.
var SMSMaxLength = sms.Limit{GSM7: 1600, UCS2: 700}

// SMSSender sends from the sender configured on a Workspace's SMS Integration.
type SMSSender interface {
	// Send hands one text to the provider, from the configured sender.
	Send(ctx context.Context, msg SMSMessage) (SMSSent, error)
}

// SMSMessage is one text to one number: the number in E.164, the text as it goes out, and where
// the provider posts the message's delivery reports (the Integration's Ingest hook).
type SMSMessage struct {
	To             string
	Body           string
	StatusCallback string
}

// SMSSent is what the provider answers to an accepted message: its id of the message, enough on
// its own to find it again (Twilio's message SID).
type SMSSent struct {
	ID string
}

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
	SMSRefusalAccount SMSRefusal = "account"
	// SMSRefusalRate is a rate signal: too many calls, a full queue. A later send gets past it.
	SMSRefusalRate SMSRefusal = "rate"
	// SMSRefusalDestination concerns the number alone: invalid, or not reachable from the sender.
	SMSRefusalDestination SMSRefusal = "destination"
	// SMSRefusalOptedOut says the person stopped the sender's messages at the provider (texted STOP
	// to it there): the number's Channel-wide opt-out (ADR 0077), and the message is Skipped.
	SMSRefusalOptedOut SMSRefusal = "opted_out"
	// SMSRefusalDeadNumber says the number reaches no handset: it does not exist or is not a mobile
	// number. It is suppressed like a hard bounce.
	SMSRefusalDeadNumber SMSRefusal = "dead_number"
	// SMSRefusalContent means the provider refused the text for its content.
	SMSRefusalContent SMSRefusal = "content"
	// SMSRefusalAmbiguous tells nothing of whom it concerns (an unknown code): it
	// is recorded on the message only, so a transient problem never suppresses a real person.
	SMSRefusalAmbiguous SMSRefusal = "ambiguous"
	// SMSRefusalTransient is a failure of the provider itself (a 5xx), which a retry may get past.
	SMSRefusalTransient SMSRefusal = "transient"
)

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
