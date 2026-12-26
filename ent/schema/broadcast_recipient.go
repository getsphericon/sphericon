package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

// BroadcastRecipient is the per-recipient delivery log for a Broadcast. It is
// the basis for delivery tracking (opens/clicks) and idempotent sending: the
// unique (broadcast_id, contact_id) index guarantees one row per recipient.
type BroadcastRecipient struct {
	ent.Schema
}

func (BroadcastRecipient) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "broadcast_recipients"}, entsql.WithUpsert(true)}
}

func (BroadcastRecipient) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "broadcast_recipients"}}
}

func (BroadcastRecipient) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("broadcast_id"),
		// Cleared (NULL) when the Contact is erased (ADR 0021, ON DELETE SET NULL): the row
		// stays as an anonymous delivery record.
		field.Int64("contact_id").
			Optional(),
		// No delivery state here (ADR 0015): this row is the frozen audience snapshot plus
		// the unsubscribe rollup. How its send ended is its Outbound message's (the message
		// carries this row's id), and it is pending until that message leaves pending.
		// When a Deferral last put this recipient's job to sleep until (ADR 0023). A
		// recipient whose job is still asleep is not queueing for a token, so the
		// backlog a deferred job waits behind counts only pending recipients that are
		// awake: no deferral recorded, or one that has passed.
		field.Time("deferred_until").
			Optional().
			Nillable(),
		// Why the recipient waits until deferred_until (ADR 0178): the cause of its latest
		// Deferral. Both are cleared when its send is decided.
		field.Enum("deferral_cause").
			GoType(deferralcause.Cause("")).
			Optional().
			Nillable(),
		// Since when the recipient waits (ADR 0178): the moment of its first Deferral, kept across
		// the later ones and cleared with the cause when its send is decided. Its Outbound message
		// keeps it once decided.
		field.Time("deferred_since").
			Optional().
			Nillable(),
		// The moment the recipient is due under a Local-time schedule (ADR 0157): its Contact's time
		// zone's reading of the schedule's date and time, frozen with the row; unset under a moment.
		// A re-planned job reads it and never computes it again.
		field.Time("due_at").
			Annotations(Attribute("frozen with the row by the plan, read by the pace")).
			Optional().
			Nillable(),
		// From when the recipient waits in the backlog for a job (ADR 0397): set while none is queued
		// for it, to the moment it may be queued from (the plan's, its due moment, the end of a wait of
		// its own), and cleared when its job is inserted.
		field.Time("queue_at").
			Annotations(Attribute("the recipient's place in the backlog: set by the plan, a Deferral and a Continue, cleared as its job is queued")).
			Optional().
			Nillable(),
		// When this recipient unsubscribed from the Broadcast's email: set once, so the
		// Broadcast's unsubscribes are a count of these. Its opens and clicks are the
		// Outbound message's stamps (ADR 0053).
		field.Time("unsubscribed_at").
			Annotations(Attribute(reasonEarliest)).
			Optional().
			Nillable(),
	}
}

func (BroadcastRecipient) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("broadcast", Broadcast.Type).
			Ref("recipients").
			Field("broadcast_id").
			Required().
			Unique(),
		edge.To("contact", Contact.Type).Field("contact_id").Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (BroadcastRecipient) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "broadcast_id", "contact_id").
			Unique().
			StorageKey("broadcast_recipients_workspace_id_broadcast_id_contact_id"),
		// Erasure and contact lookups reach this table by contact; the contact foreign key's
		// index (whole: a key's index cannot be partial).
		index.Fields("workspace_id", "contact_id").
			StorageKey("broadcast_recipients_workspace_id_contact_id"),
		// The backlog of a Broadcast, the recipients waiting longest first (ADR 0397).
		index.Fields("workspace_id", "broadcast_id", "queue_at", "id").
			Annotations(entsql.IndexWhere("queue_at IS NOT NULL")).
			StorageKey("broadcast_recipients_backlog"),
	}
}
