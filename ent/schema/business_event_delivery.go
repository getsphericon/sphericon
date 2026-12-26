package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// BusinessEventDelivery holds a verified, normalized Business event delivery until its effects are committed.
type BusinessEventDelivery struct{ ent.Schema }

func (BusinessEventDelivery) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "business_event_deliveries"}}
}

func (BusinessEventDelivery) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("connection_id").Immutable(),
		field.String("delivery_key").Immutable().Sensitive(),
		field.Bytes("normalized_delivery").Optional().Sensitive(),
		// The facts and the person of the Notification reference the delivery keeps, sealed and bound to the
		// delivery (ADR 0340): normalized_delivery holds the reference without them, until it is resolved.
		field.Text("notification_facts_encrypted").Optional().Sensitive(),
		// The digests of every subject_id, email and phone the delivery names a person by, one delivery
		// naming several. Erasure looks each up until the delivery settles (ADR 0337).
		field.Strings("person_digests").Optional().Sensitive(),
		field.JSON("operations", []businesseventprocessing.Operation{}).Optional(),
		// Only while processing; the next identity-free Track can refer to this Contact.
		field.Int64("identified_contact").Optional().Annotations(Sensitive{}),
		field.Enum("processing_state").GoType(businesseventprocessing.State("")).Annotations(Machine()),
		// When a Member acknowledged this Conflict, keeping the fact already accepted (ADR 0324), and the
		// User who did; the deletion of its Connection sets the moment and names nobody. A Conflict without it
		// keeps its store in Needs attention. The delivery outlives
		// the User, so the key clears when they are erased.
		field.Time("conflict_acknowledged_at").Annotations(Latch()).Optional().Nillable(),
		field.Int64("conflict_acknowledged_by").Optional().Nillable(),
		// When the delivery settled: applied, ignored, refused, discarded, or its Conflict acknowledged. The daily
		// sweep ends it 30 days later (ADR 0324); a waiting, failed or unacknowledged Conflict delivery has none.
		field.Time("settled_at").Optional().Nillable().
			Annotations(Attribute("the clock of the processing move or the Conflict acknowledgement that settled the delivery, written by the same update; only the retention sweep reads it, no move does")),
	}
}

func (BusinessEventDelivery) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("connection", Connection.Type).Ref("business_event_deliveries").
			Field("connection_id").Unique().Required().Immutable(),
		edge.To("identified_person", Contact.Type).
			Field("identified_contact").Unique().Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.To("conflict_acknowledger", User.Type).
			Field("conflict_acknowledged_by").
			Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (BusinessEventDelivery) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "connection_id", "delivery_key").Unique(),
		index.Fields("workspace_id", "connection_id", "id"),
		index.Fields("workspace_id", "identified_contact"),
		// The unsettled deliveries that name a person, which an Erasure and a Privacy request read (ADR 0337).
		index.Fields("person_digests").
			Annotations(entsql.IndexType("GIN"), entsql.IndexWhere("person_digests IS NOT NULL")),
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

func (BusinessEventDelivery) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "business_event_deliveries"}, entsql.WithUpsert(true)}
}
