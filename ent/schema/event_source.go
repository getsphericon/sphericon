package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// EventSource is a Workspace's door for the Events and Identify calls one customer data platform
// forwards (ADR 0236): one per platform, made on the first connect and never archived or deleted
// but with its Workspace, since its Visitors and the namespace of its client event ids belong to it.
// What is managed is its Key, which the platform presents as a bearer: it is kept as a prefix and a
// hash, like an API token's, and shown once. A row without a Key is disconnected: its door is shut,
// and issuing a Key opens it again with the same Visitors.
type EventSource struct {
	ent.Schema
}

func (EventSource) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "event_sources"},
		entsql.WithUpsert(true),
		Audited{Action: "event_source", NameField: "platform"},
	}
}

func (EventSource) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "event_sources"}}
}

func (EventSource) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The platform the Event source receives from. Set once: another platform is another row.
		field.Enum("platform").
			Values("segment", "rudderstack").
			Immutable(),
		// The public half of the Key, by which the Event source is found; null while it is
		// disconnected. Drawn at random, and replaced with the Key by each issue.
		field.String("key_prefix").
			NotEmpty().
			Optional().
			Nillable().
			Unique(),
		field.String("key_hash").
			NotEmpty().
			Optional().
			Nillable().
			Sensitive().
			Annotations(Sensitive{}),
		// Whether the Event source receives only from server-side sources, which makes its Identify
		// proven (ADR 0236). Off by default: a platform forwards browser calls too, and an Identify
		// through it is then a claim (ADR 0171). An Owner or Admin declares it.
		field.Bool("server_only").
			Annotations(Attribute("a setting the Identify intake reads on each call; no move of the row depends on it")).
			Default(false),
		// When the Key held now was issued; null while disconnected.
		field.Time("key_issued_at").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		// When the Event source last delivered: had an Event or an Identify taken, a Backfill
		// included. Null while it never has. It outlives the Key, and it is up to a minute old while
		// the platform sends (eventsources.Module.RecordDelivery). A Quiet Event source is read from it.
		field.Time("last_delivered_at").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
	}
}

func (EventSource) Edges() []ent.Edge {
	return []ent.Edge{
		// Its anonymousIds. The row is deleted only with its Workspace: the cascade only keeps a
		// Visitor from being left to the tracker's namespace by a delete.
		edge.To("visitors", Visitor.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (EventSource) Indexes() []ent.Index {
	return []ent.Index{
		// One Event source per platform: a disconnect keeps the row, so no second one is made.
		index.Fields("workspace_id", "platform").Unique(),
	}
}
