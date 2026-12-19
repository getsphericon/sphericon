package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// EventSource is the Workspace's Visitor namespace for one platform (ADR 0300).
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
		field.String("platform").
			NotEmpty().
			Immutable(),
	}
}

func (EventSource) Edges() []ent.Edge {
	return []ent.Edge{
		// Its anonymousIds. The row is deleted only with its Workspace: the cascade only keeps a
		// Visitor from being left to the tracker's namespace by a delete.
		edge.To("inputs", EventSourceInput.Type),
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
