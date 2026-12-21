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

// StoreOrderEvent holds a verified, normalized Business event delivery until its effects are committed.
type StoreOrderEvent struct{ ent.Schema }

func (StoreOrderEvent) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "store_order_events"}}
}

func (StoreOrderEvent) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("connection_id").Immutable(),
		field.String("delivery_key").Immutable().Sensitive().Annotations(Sensitive{}),
		field.Bytes("normalized_delivery").Optional().Sensitive().Annotations(Sensitive{}),
		// A delivery can carry orders for several customers. Erasure looks up each
		// address independently until the delivery settles (ADR 0337).
		field.Strings("customer_email_hashes").Optional().Sensitive().Annotations(Sensitive{}),
		field.JSON("operations", []storeorderprocessing.Operation{}).Optional(),
		// Only while processing; the next identity-free Track can refer to this Contact.
		field.Int64("identified_contact").Optional().Annotations(Sensitive{}),
		field.Enum("processing_state").GoType(storeorderprocessing.State("")).Annotations(Machine()),
		// When a Member acknowledged this Conflict, keeping the fact already accepted (ADR 0324), and the
		// User who did. A Conflict without it keeps its store in Needs attention. The delivery outlives
		// the User, so the key clears when they are erased.
		field.Time("conflict_acknowledged_at").Annotations(Latch()).Optional().Nillable(),
		field.Int64("conflict_acknowledged_by").Optional().Nillable(),
		// When the delivery settled: applied, ignored, refused, discarded, or its Conflict acknowledged. The daily
		// sweep ends it 30 days later (ADR 0324); a waiting, failed or unacknowledged Conflict delivery has none.
		field.Time("settled_at").Optional().Nillable().
			Annotations(Attribute("the clock of the processing move or the Conflict acknowledgement that settled the delivery, written by the same update; only the retention sweep reads it, no move does")),
	}
}

func (StoreOrderEvent) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("connection", Connection.Type).Ref("store_order_events").
			Field("connection_id").Unique().Required().Immutable(),
		edge.To("identified_person", Contact.Type).
			Field("identified_contact").Unique().Annotations(entsql.OnDelete(entsql.SetNull)),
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
		index.Fields("workspace_id", "identified_contact"),
		// The unsettled deliveries of a customer, which an Erasure and a Privacy request read (ADR 0337).
		index.Fields("customer_email_hashes").
			Annotations(entsql.IndexType("GIN"), entsql.IndexWhere("customer_email_hashes IS NOT NULL")),
		// Backs the key to the User who acknowledged the Conflict.
		index.Fields("conflict_acknowledged_by"),
		// The deliveries a Member has still to settle, which the Data sources page reads (ADR 0324).
		index.Fields("workspace_id", "connection_id").
			Annotations(entsql.IndexWhere("processing_state = 'failed' OR (processing_state = 'conflict' AND conflict_acknowledged_at IS NULL)")),
		// The settled deliveries, in the order the daily sweep ends them by when they settled (ADR 0324).
		index.Fields("settled_at").
			Annotations(entsql.IndexWhere("settled_at IS NOT NULL")),
	}
}

func (StoreOrderEvent) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "store_order_events"}, entsql.WithUpsert(true)}
}
