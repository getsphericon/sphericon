// Package messagefailure is what an Outbound message keeps of why it failed, where the app words
// the reason itself: a code, which each surface words for its reader (ADR 0381). Any other stored
// failure is another system's words and reads as it is.
package messagefailure

import (
	"errors"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/libs/liquid"
)

// The codes a failure is stored as.
const (
	ContentEmpty           = "content_empty"
	ContentTooLong         = "content_too_long"
	SMSUnsubscribeRequired = "sms_unsubscribe_required"
	ContactErased          = "contact_erased"
	AddressChanged         = "contact_address_changed"
	NotSetUp               = "message_not_set_up"
	RecipientUnavailable   = "recipient_unavailable"
	EnrollmentEnded        = "enrollment_ended"

	// unrenderable starts the failure of content that does not render, before the renderer's reason.
	unrenderable = "content_unrenderable: "
)

var messages = map[string]i18n.Text{
	ContentEmpty:   i18n.Msg(i18n.ReasonsMessageContentEmpty, nil),
	ContentTooLong: i18n.Msg(i18n.ReasonsMessageContentTooLong, nil),
	SMSUnsubscribeRequired: i18n.Msg(i18n.ErrorsSmsUnsubscribeRequired,
		map[string]any{"Tag": liquid.MergeTag(emailrender.UnsubscribeURLTag)}),
	ContactErased:        i18n.Msg(i18n.ReasonsMessageContactErased, nil),
	AddressChanged:       i18n.Msg(i18n.ReasonsMessageAddressChanged, nil),
	NotSetUp:             i18n.Msg(i18n.ReasonsMessageNotSetUp, nil),
	RecipientUnavailable: i18n.Msg(i18n.ReasonsMessageRecipientUnavailable, nil),
	EnrollmentEnded:      i18n.Msg(i18n.ReasonsMessageEnrollmentEnded, nil),
}

// codeError is a cause that ends a message with a code.
type codeError struct{ code string }

func (e codeError) Error() string { return e.MessageIn(i18n.English) }

// MessageIn words the cause for a reader of l, as validation reads the words of an error.
func (e codeError) MessageIn(l i18n.Language) string { return messages[e.code].In(l) }

// Cause is the error of code, for a job that ends a message for a reason the app words.
func Cause(code string) error { return codeError{code: code} }

// Of is the failure stored for a message that cause ended: its code, and otherwise its own text.
func Of(cause error) string {
	if coded, ok := errors.AsType[codeError](cause); ok {
		return coded.code
	}
	return cause.Error()
}

// Unrendered is the failure stored for content that did not render for cause: a code Cause made,
// and otherwise the renderer's reason after the code that says so.
func Unrendered(cause error) string {
	if coded, ok := errors.AsType[codeError](cause); ok {
		return coded.code
	}
	return unrenderable + cause.Error()
}

// Words is the stored failure as a text.
func Words(stored string) i18n.Text {
	if reason, ok := strings.CutPrefix(stored, unrenderable); ok {
		return i18n.Concat(i18n.Msg(i18n.ErrorsContentInvalid, nil), i18n.Raw(": "+reason))
	}
	return Reason(stored)
}

// Reason is Words for a caller that has said already that the content cannot be rendered.
func Reason(stored string) i18n.Text {
	if reason, ok := strings.CutPrefix(stored, unrenderable); ok {
		return i18n.Raw(reason)
	}
	if text, ok := messages[stored]; ok {
		return text
	}
	return i18n.Raw(stored)
}
