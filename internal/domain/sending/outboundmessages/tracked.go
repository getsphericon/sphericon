package outboundmessages

import (
	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

// IsTracked is whether an Outbound message is tracked (ADR 0120): its render decided it goes out
// tracked and its tracking was not withdrawn since. A message no render decided is untracked.
func IsTracked(msg *ent.OutboundMessage) bool {
	return msg.Tracked && msg.TrackingWithdrawnAt == nil
}

// TrackedMessages is IsTracked as a predicate: the messages that went out tracked and whose
// tracking was not withdrawn.
func TrackedMessages() predicate.OutboundMessage {
	return outboundmessage.And(outboundmessage.Tracked(true), outboundmessage.TrackingWithdrawnAtIsNil())
}

// SentTracked is the sent messages that are tracked: the denominator of a rate and of a Revenue per
// recipient (ADR 0120, ADR 0191).
func SentTracked() predicate.OutboundMessage {
	return outboundmessage.And(outboundmessage.DeliveryStateEQ(deliverystate.Sent), TrackedMessages())
}

// CreditedToSentTracked selects the Orders credited to a click of a sent tracked message
// (SentTracked) that where selects: a send cohort's numerator (ADR 0191), over the very messages its
// denominator counts.
func CreditedToSentTracked(where ...predicate.OutboundMessage) predicate.Order {
	return predicate.Order(ClickedSentTracked(order.FieldWorkspaceID, order.FieldCreditedMessageID, where...))
}

// ClickedSentTracked is CreditedToSentTracked for a table of another owner, which casts it to its
// own predicate (the Result credits, ADR 0404): it selects the rows whose column messageColumn names
// a sent tracked message of their Workspace that where selects.
func ClickedSentTracked(workspaceColumn, messageColumn string, where ...predicate.OutboundMessage) func(*sql.Selector) {
	return Clicked(workspaceColumn, messageColumn, append([]predicate.OutboundMessage{SentTracked()}, where...)...)
}

// Clicked is ClickedSentTracked whether tracked or not: it selects the rows whose column
// messageColumn names a message of their Workspace that where selects, such as what a count of
// Result credits takes (ADR 0404).
func Clicked(workspaceColumn, messageColumn string, where ...predicate.OutboundMessage) func(*sql.Selector) {
	return func(sel *sql.Selector) {
		m := sql.Table(outboundmessage.Table).As("credited_message")
		credited := sql.Select(m.C(outboundmessage.FieldID)).From(m).Where(sql.And(
			sql.ColumnsEQ(m.C(outboundmessage.FieldWorkspaceID), sel.C(workspaceColumn)),
			sql.ColumnsEQ(m.C(outboundmessage.FieldID), sel.C(messageColumn)),
		))
		outboundmessage.And(where...)(credited)
		sel.Where(sql.Exists(credited))
	}
}

// CreditedToRecipients selects the Orders credited to a click of a message of the Workspace sent to
// a Broadcast recipient whose id the subquery selects, such as those of one Variant of a Split test
// (ADR 0152). The credit keeps the clicked message, so an Order holds no column of what it was of.
func CreditedToRecipients(workspaceID int64, recipientIDs *sql.Selector) predicate.Order {
	return func(sel *sql.Selector) {
		m := sql.Table(outboundmessage.Table).As("recipient_message")
		sel.Where(sql.In(sel.C(order.FieldCreditedMessageID), sql.Select(m.C(outboundmessage.FieldID)).From(m).Where(sql.And(
			sql.EQ(m.C(outboundmessage.FieldWorkspaceID), workspaceID),
			sql.In(m.C(outboundmessage.FieldBroadcastRecipientID), recipientIDs),
		))))
	}
}

// UntrackedMessages is TrackedMessages' complement: the messages no render decided, that went out
// untracked, or whose tracking was withdrawn since.
func UntrackedMessages() predicate.OutboundMessage {
	return outboundmessage.Not(TrackedMessages())
}

// ReadWithoutDeliveryReport matches the messages read with no delivery report before the read: a read
// message reached the person, so it counts as delivered (WhatsApp, ADR 0079). One reported
// undelivered is not among them.
func ReadWithoutDeliveryReport() predicate.OutboundMessage {
	return outboundmessage.And(
		outboundmessage.ReadAtNotNil(), outboundmessage.DeliveredAtIsNil(), outboundmessage.UndeliveredAtIsNil(),
	)
}

// DeliveredMessages matches the messages a figure counts as delivered: those the provider reported
// delivered, and those read without that report.
func DeliveredMessages() predicate.OutboundMessage {
	return outboundmessage.Or(outboundmessage.DeliveredAtNotNil(), ReadWithoutDeliveryReport())
}
