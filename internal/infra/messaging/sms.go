package messaging

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/internal/vocabulary/smsrefusal"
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

// SMSError is a refusal of the provider's API: the provider's error code, its
// message in its own words, and whom the refusal concerns as the provider's adapter reads the code.
type SMSError struct {
	Code    int
	Message string
	Refusal smsrefusal.Refusal
}

// Reason is the refusal as a message records it: the provider's words and its code.
func (e *SMSError) Reason() string {
	if e.Code == 0 {
		return e.Message
	}
	return fmt.Sprintf("%s (error %d)", e.Message, e.Code)
}

func (e *SMSError) Error() string {
	return fmt.Sprintf("sms: 0 (code %d) %s", e.Code, e.Message)
}
