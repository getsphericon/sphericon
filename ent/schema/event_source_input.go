package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/inputtrust"
)

// EventSourceInput owns the trust and delivery history of one feed (ADR 0300).
type EventSourceInput struct {
	ent.Schema
}

func (EventSourceInput) Annotations() []schema.Annotation {
	return []schema.Annotation{Audited{Action: "event_source_input", NameField: "name"}}
}

func (EventSourceInput) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "event_source_inputs"}, ArchiveMixin{}}
}

func (EventSourceInput) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("event_source_id").Immutable(),
		field.String("name").NotEmpty(),
		field.Bool("is_default").Immutable().Annotations(Attribute(reasonFact)),
		field.Bool("enabled").Annotations(Attribute(reasonSetting)),
		// Elevation revokes all existing Keys and issues a replacement.
		field.Enum("trust_state").GoType(inputtrust.State("")).Annotations(Machine()),
		field.Time("last_delivered_at").Optional().Nillable().Annotations(Attribute(reasonLatest)),
	}
}

func (EventSourceInput) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("event_source", EventSource.Type).Ref("inputs").Field("event_source_id").
			Unique().Required().Immutable().Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("keys", EventSourceKey.Type),
	}
}

func (EventSourceInput) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "event_source_id"),
		index.Fields("workspace_id", "event_source_id", "is_default").Unique().
			Annotations(entsql.IndexWhere("is_default"), UniqueOverAll{Reason: "an archived Default retains its identity"}),
	}
}
