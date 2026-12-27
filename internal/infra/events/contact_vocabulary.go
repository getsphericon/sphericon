package events

import (
	"context"
	"unicode/utf8"
)

// What the Event log and the consent reads share with the types of the contacts context
// (contactevents): the keys of the properties a row holds, the ways an opt-out is made, and the
// contexts of a Rule's work and of a write through an Agent connection without mcp:send.

// MaxReceivedText is the most of a message a received Event (contactevents.TelegramReceived, sendingevents.SmsReceived)
// keeps, in bytes (1 KiB).
const MaxReceivedText = 1024

// TagProperty is the key of the property naming the Tag of a Tag change (contactevents.ContactTagChange), by its name.
const TagProperty = "tag"

// FieldKeyProperty is the key of the property naming the Custom field of a field change
// (contactevents.ContactFieldChanged), by its key.
const FieldKeyProperty = "customFieldKey"

// OutboundMessageIDProperty is the key of the Event property naming the Outbound message an Event
// of a send is about.
const OutboundMessageIDProperty = "outboundMessageId"

// SendingSourceProperty is the key of the Event property naming the kind of the Sending source a
// send was made under, or an email opt-out left.
const SendingSourceProperty = "sendingSource"

// TopicIDProperty is the key of the Event property naming the Topic of a `topic` Sending source an
// email opt-out left or returned to (ADR 0276).
const TopicIDProperty = "topicId"

// ReceivedText is a message's text as a received Event keeps it: cut at MaxReceivedText bytes,
// never inside a character.
func ReceivedText(s string) string {
	n := MaxReceivedText
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// ViaProperty is the property of a Contact's Event that says how its fact came about: how the
// person stopped or returned, or why the Contact lost a Telegram chat.
const ViaProperty = "via"

// Ways a Contact stops marketing on a Channel, the `via` property of email.unsubscribed,
// telegram.unsubscribed and sms.unsubscribed.
const (
	// UnsubscribedByKeyword is `/stop` or a STOP keyword.
	UnsubscribedByKeyword = "keyword"
	// UnsubscribedByButton is a press on a message's unsubscribe button, or on the Channel's own
	// control that stops marketing (WhatsApp's "stop promotions").
	UnsubscribedByButton = "button"
	// UnsubscribedByBlock is the person blocking the bot, which Telegram reported by an update or
	// by refusing a send.
	UnsubscribedByBlock = "block"
	// UnsubscribedByLink is a click on the `unsubscribe_url` link of a message, scoped to its source:
	// on email the opt-out made on the page that link leads to.
	UnsubscribedByLink = "link"
	// UnsubscribedByOneClick is a mailbox provider's one-click request on an email's
	// `List-Unsubscribe` link (`List-Unsubscribe-Post`, RFC 8058).
	UnsubscribedByOneClick = "one_click"
	// UnsubscribedByManual is an opt-out recorded by hand, in the app or by an Agent connection.
	UnsubscribedByManual = "manual"
	// UnsubscribedByAPI is an opt-out an API token recorded through the external API (ADR 0270): the
	// one way the customer's server lifts.
	UnsubscribedByAPI = "api"
	// UnsubscribedByImported is an opt-out an import brought from another platform (ADR 0138).
	UnsubscribedByImported = "imported"
	// UnsubscribedByAction is an opt-out a Rule's Action or an Automation's Step recorded (ADR 0277).
	UnsubscribedByAction = "action"
	// UnsubscribedByRefusedSend is a provider refusing a send because the number opted out.
	UnsubscribedByRefusedSend = "refused_send"
)

type causeKey struct{}

// CausedBy returns ctx for the work of a Rule's Action: an event published in it carries cause
// as its envelope's CausedBy, and the Rules consumer skips it, so Rules never chain (ADR 0054).
// It is not carried into the jobs the work queues: the steps of an Enrollment a Rule made are the
// Automation's, not the Rule's.
func CausedBy(ctx context.Context, cause string) context.Context {
	return context.WithValue(ctx, causeKey{}, cause)
}

// causeOf is the cause ctx carries, "" outside the work of a Rule's Action.
func causeOf(ctx context.Context) string {
	cause, _ := ctx.Value(causeKey{}).(string)
	return cause
}

type sendLockKey struct{}

// SendLocked returns ctx for a write made through an Agent connection without mcp:send (ADR 0132): an
// event published in it carries the mark on its envelope (Envelope.SendLocked), and a marked Event
// enrolls no one and fires no Rule, so what such an Agent connection writes starts nothing that sends. Like
// CausedBy, it is not carried into the jobs the write queues.
func SendLocked(ctx context.Context) context.Context {
	return context.WithValue(ctx, sendLockKey{}, true)
}

// IsSendLocked reports whether ctx is that of a write made through an Agent connection without mcp:send
// (SendLocked): what is written in it is marked, the Contact as the events it publishes.
func IsSendLocked(ctx context.Context) bool {
	locked, _ := ctx.Value(sendLockKey{}).(bool)
	return locked
}
