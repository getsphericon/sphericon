package outboundmessages

import (
	"errors"
	"strings"

	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/telegramrender"
	"github.com/getsphericon/sphericon/libs/liquid"
	"github.com/getsphericon/sphericon/libs/sms"
)

// The rules and the hosts of a Message content (ADR 0078, ADR 0132) are the content's own, the same
// whatever sends it (a Broadcast, an Automation's send step): Check when it is written,
// CheckWritten when it is armed to go out (a Broadcast's Schedule, an Automation's Publish), Hosts
// for its review. A draft may be written with nothing to send yet, or past its Channel's length,
// and cut down before it is armed.

// ErrNothingToSend refuses armed content that has nothing to send: a blank text, or a Telegram
// message with neither a text nor an image.
var ErrNothingToSend = errors.New("the message has nothing to send")

// A PartError is a refusal of one part of a Message content, by the field of the part (fieldname).
type PartError struct {
	Field string
	Err   error
}

func (e *PartError) Error() string { return e.Err.Error() }
func (e *PartError) Unwrap() error { return e.Err }

// part is err as a refusal of the part field, nil for nil.
func part(field string, err error) error {
	if err == nil {
		return nil
	}
	return &PartError{Field: field, Err: err}
}

// Parts are the refusals of the parts of a content Check joined, in the order it checked them.
func Parts(err error) []*PartError {
	var out []*PartError
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, e := range joined.Unwrap() {
			if p, ok := errors.AsType[*PartError](e); ok {
				out = append(out, p)
			}
		}
		return out
	}
	if p, ok := errors.AsType[*PartError](err); ok {
		out = append(out, p)
	}
	return out
}

// Check refuses the parts of the email that cannot render: a subject and body that Liquid and the
// HTML parser do not take.
func (c EmailContent) Check(int) error {
	return part(fieldname.Body, emailrender.Check(c.Subject, c.Body))
}

// CheckWritten never refuses an email: its subject and body may be anything that renders.
func (EmailContent) CheckWritten() error { return nil }

// Check refuses the parts of the Telegram message that sphericon or Telegram would refuse,
// whatever their length: a text whose Liquid does not render, an image that is no https URL, too
// many or malformed buttons, an opt-out label too long. A part left empty is none.
func (c TelegramContent) Check(int) error {
	return errors.Join(
		part(fieldname.Text, telegramrender.Check(c.Text)),
		part(fieldname.ImageURL, telegramrender.CheckImage(c.ImageURL)),
		part(fieldname.Buttons, telegramrender.CheckButtons(c.Buttons)),
		part(fieldname.UnsubscribeButton, telegramrender.CheckUnsubscribeButton(c.UnsubscribeButton)),
	)
}

// CheckWritten refuses a Telegram message with neither a text nor an image, and one whose text,
// as written, is over Telegram's limit (1024 with an image, 4096 without). What a text renders to
// may still be longer or shorter; a message over the limit once rendered fails its own send.
func (c TelegramContent) CheckWritten() error {
	hasImage := c.ImageURL != ""
	if strings.TrimSpace(c.Text) == "" && !hasImage {
		return ErrNothingToSend
	}
	return telegramrender.CheckWritten(c.Text, hasImage)
}

// Check refuses an SMS text whose Liquid does not render, and one longer than the provider sends:
// its links counted as short links of linkLength characters when they are tracked, as written when
// not. Twilio is the one SMS provider, so its limit is the one a text is held to.
func (c SMSContent) Check(linkLength int) error {
	if c.NoLinkTracking {
		linkLength = 0
	}
	_, err := liquid.Render(c.Text, map[string]any{})
	return part(fieldname.Text, errors.Join(err, sms.CheckLength(c.Text, twilio.MaxLength, linkLength)))
}

// CheckWritten refuses a blank SMS text: it has nothing to send.
func (c SMSContent) CheckWritten() error {
	if strings.TrimSpace(c.Text) == "" {
		return ErrNothingToSend
	}
	return nil
}

// Hosts is the email's body.
func (c EmailContent) Hosts() contenthosts.Message {
	return contenthosts.Message{Channel: c.Channel(), HTML: c.Body}
}

// Hosts is the Telegram message's text, image and buttons.
func (c TelegramContent) Hosts() contenthosts.Message {
	return contenthosts.Message{Channel: c.Channel(), Text: c.Text, ImageURL: c.ImageURL, Buttons: c.Buttons}
}

// Hosts is the SMS's text.
func (c SMSContent) Hosts() contenthosts.Message {
	return contenthosts.Message{Channel: c.Channel(), Text: c.Text}
}
