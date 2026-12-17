package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// EventSourceIdentify remembers one successful Identify in its Event source's namespace (ADR 0295).
type EventSourceIdentify struct {
	ent.Schema
}

func (EventSourceIdentify) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "event_source_identifies"},
		entsql.WithUpsert(true),
	}
}

func (EventSourceIdentify) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "event_source_identifies"}}
}

func (EventSourceIdentify) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("event_source_id").Immutable(),
		// A fixed-size lookup key for an arbitrary platform message ID.
		field.Bytes("message_id_hash").Immutable(),
	}
}

func (EventSourceIdentify) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("event_source", EventSource.Type).
			Field("event_source_id").
			Required().
			Unique().
			Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (EventSourceIdentify) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "event_source_id", "message_id_hash").Unique().
			StorageKey("event_source_identifies_source_message_key"),
		index.Fields("created_at", "id"),
	}
}
