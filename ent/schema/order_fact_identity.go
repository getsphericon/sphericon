package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// OrderFactIdentity binds an opaque Event, completion or refund identity to its accepted
// financial input before the asynchronous Orders projection runs (ADR 0064).
type OrderFactIdentity struct{ ent.Schema }

func (OrderFactIdentity) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "order_fact_identities"}}
}

func (OrderFactIdentity) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "order_fact_identities"}}
}

func (OrderFactIdentity) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.String("identity_key").NotEmpty().Immutable(),
		field.String("fingerprint").NotEmpty().Immutable(),
		// An adjustment before its completion may have no interpreted currency yet.
		field.String("currency").Optional().Immutable(),
		// RFC3339Nano preserves the sender's instant. A PostgreSQL timestamp loses submicrosecond differences.
		field.String("occurrence_time").NotEmpty().Immutable(),
	}
}

func (OrderFactIdentity) Indexes() []ent.Index {
	return []ent.Index{index.Fields("workspace_id", "identity_key").Unique()}
}
