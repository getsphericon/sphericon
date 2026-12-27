package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// IntegrationLimiter stores the per-second bucket of an Integration whose Provider reports a limit of
// that route alone (ADR 0403). A send spends it together with its Connection's buckets. Its
// separate row lets sends spend it without changing or upgrading a lock on the Integration.
type IntegrationLimiter struct {
	ent.Schema
}

func (IntegrationLimiter) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "integration_limiters"},
		entsql.WithUpsert(true),
	}
}

func (IntegrationLimiter) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "integration_limiters"}}
}

func (IntegrationLimiter) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("integration_id").
			Unique().
			Immutable(),
		// Messages the per-second bucket holds as of refilled_at, as ConnectionLimiter's.
		field.Float("second_tokens").
			Optional().
			Nillable(),
		// The instant the bucket was last topped up.
		field.Time("refilled_at").
			Annotations(Attribute(reasonBucket)),
	}
}

func (IntegrationLimiter) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("integration", Integration.Type).
			Ref("limiter").
			Field("integration_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (IntegrationLimiter) Indexes() []ent.Index {
	return []ent.Index{
		// Serves both foreign keys: the Workspace's and the Integration's composite one.
		index.Fields("workspace_id", "integration_id"),
	}
}
