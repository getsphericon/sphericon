package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// EventSourceKey holds the public prefix and hash of an input credential (ADR 0300).
type EventSourceKey struct {
	ent.Schema
}

func (EventSourceKey) Annotations() []schema.Annotation {
	return []schema.Annotation{Audited{Action: "event_source_key", NameField: "prefix"}}
}

func (EventSourceKey) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "event_source_keys"}}
}

func (EventSourceKey) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("event_source_input_id").Immutable(),
		field.String("prefix").NotEmpty().Unique().Immutable(),
		field.String("hash").NotEmpty().Immutable().Sensitive().Annotations(Sensitive{}),
		field.Time("issued_at").Immutable().Annotations(Attribute(reasonHistory)),
		field.Time("expires_at").Optional().Nillable().Annotations(Attribute(reasonExpiry)),
		field.Time("last_used_at").Optional().Nillable().Annotations(Attribute(reasonLatest)),
	}
}

func (EventSourceKey) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("event_source_input", EventSourceInput.Type).Ref("keys").Field("event_source_input_id").
			Unique().Required().Immutable().Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (EventSourceKey) Indexes() []ent.Index {
	return []ent.Index{index.Fields("workspace_id", "event_source_input_id")}
}
