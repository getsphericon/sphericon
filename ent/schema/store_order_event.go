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
		// When a Member acknowledged this Conflict, keeping the fact already accepted (ADR 0324), and the
		// User who did. A Conflict without it keeps its store in Needs attention. The delivery outlives
		// the User, so the key clears when they are erased.
		field.Time("conflict_acknowledged_at").Annotations(Latch()).Optional().Nillable(),
		field.Int64("conflict_acknowledged_by").Optional().Nillable(),
	}
}

func (StoreOrderEvent) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("connection", Connection.Type).Ref("store_order_events").
			Field("connection_id").Unique().Required().Immutable(),
		edge.To("conflict_acknowledger", User.Type).
			Field("conflict_acknowledged_by").
			Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (StoreOrderEvent) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "connection_id", "delivery_key").Unique(),
		index.Fields("workspace_id", "connection_id", "id"),
		// Backs the key to the User who acknowledged the Conflict.
		index.Fields("conflict_acknowledged_by"),
		// The deliveries a Member has still to settle, which the Data sources page reads (ADR 0324).
		index.Fields("workspace_id", "connection_id").
			Annotations(entsql.IndexWhere("processing_state = 'failed' OR (processing_state = 'conflict' AND conflict_acknowledged_at IS NULL)")),
		// The settled deliveries, in the order the daily sweep ends them by when they settled (ADR 0324).
		index.Fields("updated_at").
			Annotations(entsql.IndexWhere("processing_state IN ('applied', 'invalid', 'discarded') OR (processing_state = 'conflict' AND conflict_acknowledged_at IS NOT NULL)")),
	}
}

func (StoreOrderEvent) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "store_order_events"}, entsql.WithUpsert(true)}
}
