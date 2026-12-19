package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/storeorderprocessing"
)

// StoreOrderEvent holds a verified, normalized paid-order fact until its effects are committed.
type StoreOrderEvent struct{ ent.Schema }

func (StoreOrderEvent) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "store_order_events"}}
}

func (StoreOrderEvent) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("connection_id").Immutable(),
		field.String("delivery_key").Immutable().Sensitive().Annotations(Sensitive{}),
		field.Bytes("normalized_order").Optional().Sensitive().Annotations(Sensitive{}),
		field.Enum("processing_state").GoType(storeorderprocessing.State("")).Annotations(Machine()),
	}
}

func (StoreOrderEvent) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("connection", Connection.Type).Ref("store_order_events").
			Field("connection_id").Unique().Required().Immutable(),
	}
}

func (StoreOrderEvent) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "connection_id", "delivery_key").Unique(),
		index.Fields("workspace_id", "connection_id", "id"),
	}
}

func (StoreOrderEvent) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "store_order_events"}, entsql.WithUpsert(true)}
}
