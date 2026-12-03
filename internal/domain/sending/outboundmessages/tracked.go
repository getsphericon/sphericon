package outboundmessages

import (
	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

// A message's WithdrawalTombstone is kept by message retention (outboundmessagesunchecked) in the
// transaction that deletes the message.
var _ = db.Declare(db.Fault("withdrawal_tombstones_workspace_id_outbound_message_id",
	"message retention keeps a message's tombstone in the transaction that deletes the message, which is deleted once"))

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
	return outboundmessage.And(outboundmessage.StatusEQ(outboundmessage.StatusSent), TrackedMessages())
}

// CreditedToSentTracked selects the Orders credited to a click of a live sent tracked message
// (SentTracked) that where selects: a send cohort's numerator (ADR 0191), over the very messages its
// denominator counts. A credit whose message retention deleted names no live message, so it leaves
// the cohort with its message, as the message leaves the cohort's tracked messages.
func CreditedToSentTracked(where ...predicate.OutboundMessage) predicate.Order {
	return func(sel *sql.Selector) {
		m := sql.Table(outboundmessage.Table).As("credited_message")
		live := sql.Select(m.C(outboundmessage.FieldID)).From(m).Where(sql.And(
			sql.ColumnsEQ(m.C(outboundmessage.FieldWorkspaceID), sel.C(order.FieldWorkspaceID)),
			sql.ColumnsEQ(m.C(outboundmessage.FieldID), sel.C(order.FieldCreditedMessageID)),
		))
		outboundmessage.And(append([]predicate.OutboundMessage{SentTracked()}, where...)...)(live)
		sel.Where(sql.Exists(live))
	}
}

// UntrackedMessages is TrackedMessages' complement: the messages no render decided, that went out
// untracked, or whose tracking was withdrawn since.
func UntrackedMessages() predicate.OutboundMessage {
	return outboundmessage.Not(TrackedMessages())
}

// TrackingWithdrawn is whether the tracking of an Outbound message was withdrawn since its send (ADR
// 0120), by a refusal or by the Workspace's default: what message retention keeps of the message
// once it deletes it (a WithdrawalTombstone), so that no click of it credits an Order then either.
func TrackingWithdrawn(msg *ent.OutboundMessage) bool {
	return msg.TrackingWithdrawnAt != nil
}
