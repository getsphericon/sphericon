package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// TestSendReceipt identifies a provider's callback for a Test send, which has no
// Outbound message. Only the digests of its destination and provider id are kept.
type TestSendReceipt struct{ ent.Schema }

func (TestSendReceipt) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "test_send_receipts"}}
}

func (TestSendReceipt) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "test_send_receipts"}}
}

func (TestSendReceipt) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("integration_id").Immutable(),
		field.String("destination_digest").NotEmpty().Immutable(),
		// Nil while the sender is waiting for the provider's acceptance.
		field.String("provider_id_digest").Optional().Nillable().NotEmpty(),
	}
}

func (TestSendReceipt) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("integration", Integration.Type).Ref("test_send_receipts").
			Field("integration_id").Unique().Required().Immutable(),
	}
}

func (TestSendReceipt) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "integration_id", "destination_digest", "provider_id_digest"),
		index.Fields("workspace_id", "destination_digest"),
		index.Fields("created_at"),
	}
}
