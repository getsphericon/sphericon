package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookwait"
)

// WebhookDelivery is one event sent to one Webhook endpoint, kept with its signed body for 30 days
// (ADR 0345): the delivery job reads the body from here, not from its own arguments, and a
// Redelivery sends it again. It is a diagnostic record, not a fact (ADR 0215). The Contact's row
// takes the Contact's deliveries with it in an Erasure (ADR 0021).
type WebhookDelivery struct {
	ent.Schema
}

func (WebhookDelivery) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "webhook_deliveries"},
		// The dispatcher keeps a delivery with ON CONFLICT DO NOTHING: a dispatch queued again finds it kept.
		entsql.WithUpsert(true),
	}
}

func (WebhookDelivery) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "webhook_deliveries"}}
}

func (WebhookDelivery) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("webhook_endpoint_id").Immutable(),
		// The Contact the event concerns; null for an event about none.
		field.Int64("contact_id").Optional().Nillable().Immutable(),
		// The webhook-id a receiver drops a repeated delivery by; the id of the attempts of it.
		field.String("delivery_id").Immutable(),
		field.String("event_type").Immutable(),
		// The signed JSON payload, byte for byte.
		field.Bytes("body").Immutable(),
		// What the delivery waits for (ADR 0418): waiting while its job has not had its turn, parked
		// while it has no job because its endpoint is disabled, null once it had its turn or was given up.
		// It is waiting from the moment it is kept.
		field.Enum("wait_state").
			GoType(webhookwait.State("")).
			Annotations(Machine()).
			Optional().
			Nillable(),
	}
}

func (WebhookDelivery) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("webhook_endpoint", WebhookEndpoint.Type).
			Ref("deliveries").
			Field("webhook_endpoint_id").
			Unique().
			Required().
			Immutable(),
		edge.To("contact", Contact.Type).
			Field("contact_id").
			Unique().
			Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (WebhookDelivery) Indexes() []ent.Index {
	return []ent.Index{
		// One delivery of an event per endpoint: a dispatch queued again leaves the one it made.
		index.Fields("workspace_id", "webhook_endpoint_id", "delivery_id").Unique(),
		// Serves the Contact's foreign key.
		index.Fields("workspace_id", "contact_id"),
		// Serves the pruning by age.
		index.Fields("created_at"),
		// What waits for an endpoint, the oldest first: how many, since when, and what an enable queues
		// again. Partial, since nearly every kept delivery had its turn.
		index.Fields("workspace_id", "webhook_endpoint_id", "wait_state", "created_at", "id").
			StorageKey("webhook_deliveries_waiting").
			Annotations(entsql.IndexWhere("wait_state IS NOT NULL")),
	}
}
