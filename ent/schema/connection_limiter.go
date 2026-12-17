package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ConnectionLimiter stores the shared rate and daily quota buckets for a Connection.
// Its separate row lets sends spend quota without changing or upgrading a lock on the Connection.
type ConnectionLimiter struct {
	ent.Schema
}

func (ConnectionLimiter) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "connection_limiters"},
		entsql.WithUpsert(true),
	}
}

func (ConnectionLimiter) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "connection_limiters"}}
}

func (ConnectionLimiter) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("connection_id").
			Unique().
			Immutable(),
		// Messages the per-second bucket holds as of refilled_at, at most the max_per_second in
		// force at that write (a limit lowered since leaves it above until the next one). It may
		// go below zero (a bucket in debt). NULL is a full bucket: one not spent from yet, or
		// not limited at its last write.
		field.Float("second_tokens").
			Optional().
			Nillable(),
		// Messages the rolling 24-hour bucket holds as of refilled_at, at most the max_per_day in
		// force at that write; above it, below zero and NULL as for second_tokens.
		field.Float("day_tokens").
			Optional().
			Nillable(),
		// The instant both buckets were last topped up.
		field.Time("refilled_at").
			Annotations(Attribute(reasonBucket)),
	}
}

func (ConnectionLimiter) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("connection", Connection.Type).
			Ref("limiter").
			Field("connection_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (ConnectionLimiter) Indexes() []ent.Index {
	return []ent.Index{
		// Serves both foreign keys: the Workspace's and the Connection's composite one.
		index.Fields("workspace_id", "connection_id"),
	}
}
