package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// WithdrawalTombstone is what message retention (ADR 0143) keeps of an Outbound message whose
// tracking was withdrawn (ADR 0120) once it deletes the message: its id, so a click Event that
// names it still credits no Order (outboundmessages.LastClick), as a click of the withdrawn
// message did while it was there. The Events stay as they were recorded (ADR 0002). Message
// retention writes it in the transaction that deletes the message, and nothing rewrites it.
// created_at is when the message was deleted: no click of a message is recorded once it is gone,
// so every Event that names it was stored before, and the Event retention run (ADR 0019) deletes
// the tombstone by that age, after the Events of the same age.
type WithdrawalTombstone struct {
	ent.Schema
}

func (WithdrawalTombstone) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "withdrawal_tombstones"}}
}

func (WithdrawalTombstone) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The deleted Outbound message's id.
		field.Int64("outbound_message_id").
			Immutable().
			Annotations(ScopedRef{
				Unchecked: true,
				Reason:    "tombstone of a deleted Outbound message: it outlives the message row, since the click Events that name the message do",
			}),
	}
}

func (WithdrawalTombstone) Indexes() []ent.Index {
	return []ent.Index{
		// One per message, which a message deleted once has; LastClick looks a message up by it.
		index.Fields("workspace_id", "outbound_message_id").
			Unique().
			StorageKey("withdrawal_tombstones_workspace_id_outbound_message_id"),
		// The prune by age of the Event retention run.
		index.Fields("created_at"),
	}
}
