package messaging

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappmessage"
)

// WhatsAppMediaKind is the kind of file a template's media header carries.
type WhatsAppMediaKind = whatsappmessage.MediaKind

// The kinds of a media header.
const (
	WhatsAppImage    = whatsappmessage.Image
	WhatsAppVideo    = whatsappmessage.Video
	WhatsAppDocument = whatsappmessage.Document
)

// WhatsAppSender sends from the business phone number configured on a WhatsApp Integration, and
// reads the templates of its Messaging account.
type WhatsAppSender interface {
	// Send hands one marketing template with its values to the provider.
	Send(ctx context.Context, msg WhatsAppMessage) (WhatsAppSent, error)
	// Templates is every template of the number's Messaging account, of every status and
	// category, read from the provider now: sphericon keeps no copy (ADR 0078).
	Templates(ctx context.Context) ([]WhatsAppTemplate, error)
}

// WhatsAppMessage is one template to one number: the number in E.164 and the values that fill the
// template, already rendered.
type WhatsAppMessage struct {
	To       string
	Template string
	Language string
	// Body are the values of the body's variables, in the template's order.
	Body []WhatsAppParameter
	// HeaderText is the value of the text header's variable, nil for none.
	HeaderText *WhatsAppParameter
	// HeaderMedia is the file of a media header, nil for none. At most one of the two is set.
	HeaderMedia *WhatsAppMedia
	Buttons     []WhatsAppURLButton
}

// WhatsAppParameter is the value of one template variable: Name is set for a named variable and
// empty for a numbered one, whose value goes by its place.
type WhatsAppParameter struct {
	Name string
	Text string
}

// WhatsAppMedia is the file of a media header, which the provider downloads from the link.
type WhatsAppMedia struct {
	Kind WhatsAppMediaKind
	Link string
}

// WhatsAppURLButton fills the variable of the URL button at Index, its place among the template's
// buttons, from 0.
type WhatsAppURLButton struct {
	Index  int
	Name   string
	Suffix string
}

// WhatsAppSent is what the provider answers to an accepted message: its id of the message.
type WhatsAppSent struct {
	ID string
}

// WhatsAppRefusal says whom a definite refusal of a send concerns (ADR 0079, ADR 0403).
type WhatsAppRefusal string

// The refusals of a WhatsApp send. A rate signal and a failure of the executor are no refusal:
// they are ErrBusy, ErrExecutorBusy, ErrNotAnswering, ErrQuotaExceeded or ErrNoProvider.
const (
	// WhatsAppRefusedAccount is the app's token or a permission of it: every number of the app.
	WhatsAppRefusedAccount WhatsAppRefusal = "account"
	// WhatsAppRefusedNumber is the business phone number, its Messaging account or its payment,
	// or a number not connected: this sender alone.
	WhatsAppRefusedNumber WhatsAppRefusal = "number"
	// WhatsAppRefusedTemplate is a template that is gone, paused or disabled.
	WhatsAppRefusedTemplate WhatsAppRefusal = "template"
	// WhatsAppRefusedMarketingStopped is a person who stopped the business's marketing.
	WhatsAppRefusedMarketingStopped WhatsAppRefusal = "marketing_stopped"
	// WhatsAppRefusedLimit is a message Meta withholds by its own rules on what a person
	// receives. It is never retried.
	WhatsAppRefusedLimit WhatsAppRefusal = "recipient_limited"
	// WhatsAppRefusedRecipient is a number WhatsApp does not reach, or an answer that tells
	// nothing more.
	WhatsAppRefusedRecipient WhatsAppRefusal = "recipient"
	// WhatsAppRefusedContent is a message the provider does not take as it is written.
	WhatsAppRefusedContent WhatsAppRefusal = "content"
)

// whatsAppRefusalWords are each refusal as a person reads it. The provider's own words stay out of an answer: they
// can quote the message or the recipient.
var whatsAppRefusalWords = map[WhatsAppRefusal]string{
	WhatsAppRefusedAccount:          "the provider refuses the app's access token or permissions",
	WhatsAppRefusedNumber:           "the provider refuses the sender's number",
	WhatsAppRefusedTemplate:         "the template is not available",
	WhatsAppRefusedMarketingStopped: "the person stopped marketing messages",
	WhatsAppRefusedLimit:            "not delivered by Meta's limit on marketing messages to a person",
	WhatsAppRefusedRecipient:        "the number cannot receive the message",
	WhatsAppRefusedContent:          "the message was not accepted",
}

// WhatsAppError is a definite refusal of the provider: whom it concerns and the provider's error
// code, 0 when it gave none.
type WhatsAppError struct {
	Code    int
	Refusal WhatsAppRefusal
}

// Reason is the refusal as a message records it: words for it and the provider's code.
func (e *WhatsAppError) Reason() string {
	words := whatsAppRefusalWords[e.Refusal]
	if e.Code == 0 {
		return words
	}
	return fmt.Sprintf("%s (error %d)", words, e.Code)
}

func (e *WhatsAppError) Error() string { return "whatsapp: " + e.Reason() }

// WhatsAppTemplate is a template as the Messaging account holds it now.
type WhatsAppTemplate struct {
	Name     string
	Language string
	// Category and Status are the provider's own values, such as MARKETING and APPROVED.
	Category string
	Status   string
	// Header is the template's header, nil when it has none.
	Header *WhatsAppTemplateHeader
	Body   WhatsAppTemplateText
	Footer string
	// Buttons are the template's buttons in their order.
	Buttons []WhatsAppTemplateButton
	// Fillable says a send can carry every value the template needs.
	Fillable bool
}

// Offered reports whether a marketing send can use the template: approved, marketing and needing
// nothing a send cannot carry.
func (t WhatsAppTemplate) Offered() bool {
	return t.Approved() && t.Marketing() && t.Fillable
}

// Approved reports whether Meta has approved the template and not paused or disabled it since.
func (t WhatsAppTemplate) Approved() bool { return t.Status == "APPROVED" }

// Withdrawn reports whether Meta will not let the template be sent again as it is: disabled, rejected
// (also after an approval) or deleted. A paused one, one in review or appeal and a status the app
// does not know may come back.
func (t WhatsAppTemplate) Withdrawn() bool {
	switch t.Status {
	case "DISABLED", "REJECTED", "DELETED", "PENDING_DELETION":
		return true
	}
	return false
}

// Marketing reports whether the template is of the marketing category.
func (t WhatsAppTemplate) Marketing() bool {
	return t.Category == "MARKETING"
}

// WhatsAppTemplateVariable is one variable of a template's text or button URL: what stands between
// its braces, and the name its value is sent under, empty for a numbered one.
type WhatsAppTemplateVariable struct {
	Placeholder   string
	ParameterName string
}

// WhatsAppTemplateText is a text of a template with its variables.
type WhatsAppTemplateText struct {
	Text      string
	Variables []WhatsAppTemplateVariable
}

// WhatsAppTemplateHeader is a template's header: a text, or a media header of MediaKind.
type WhatsAppTemplateHeader struct {
	WhatsAppTemplateText

	MediaKind *WhatsAppMediaKind
}

// WhatsAppButtonKind is what a template's button does.
type WhatsAppButtonKind string

// The kinds of a button the app tells apart.
const (
	WhatsAppButtonURL         WhatsAppButtonKind = "url"
	WhatsAppButtonPhoneNumber WhatsAppButtonKind = "phone_number"
	WhatsAppButtonQuickReply  WhatsAppButtonKind = "quick_reply"
	WhatsAppButtonOther       WhatsAppButtonKind = "other"
)

// WhatsAppTemplateButton is one button of a template.
type WhatsAppTemplateButton struct {
	// Index is its place among the template's buttons, from 0.
	Index       int
	Kind        WhatsAppButtonKind
	Text        string
	URL         string
	PhoneNumber string
	// Variables is the URL's variable, whose value is the button's suffix; at most one.
	Variables []WhatsAppTemplateVariable
	// TracksSuffix says a link mapped to the suffix is tracked in this Workspace: the app's own
	// word, not the Provider's.
	TracksSuffix bool
	// OptOut is set on a quick reply whose tap the app reads as an opt-out; the list the app
	// answers sets it, not the Provider.
	OptOut bool
	// OpensUnsubscribeLink and BreaksUnsubscribeLink say what the button does with the unsubscribe
	// link written into its suffix, set by the app as OptOut is.
	OpensUnsubscribeLink, BreaksUnsubscribeLink bool
}
