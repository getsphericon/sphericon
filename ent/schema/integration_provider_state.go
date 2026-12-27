package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// IntegrationProviderState is what the provider last said about one Integration (ADR 0168): the
// time of its last Delivery notice, and what it reports of that route alone (ADR 0403). What the
// provider says about the account is its Connection's (ConnectionProviderState, ADR 0327).
// Callbacks, quota reads and sends write it, so it lives beside the Integration and moves no
// revision of it; one row per Integration, made with it.
type IntegrationProviderState struct {
	ent.Schema
}

func (IntegrationProviderState) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "integration_provider_state"},
	}
}

func (IntegrationProviderState) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "integration_provider_states"}}
}

func (IntegrationProviderState) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("integration_id").
			Unique().
			Immutable(),
		// Receipt time of the most recent accepted Delivery notice for this Integration (ADR 0284).
		field.Time("last_delivery_notice_at").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		// Receipt time of the latest WhatsApp message that came without the number of a person whose
		// number is known by their user id (ADR 0155): the sign that the business portfolio's contact
		// book is off. Needs attention reads it.
		field.Time("numberless_message_at").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		// What the Provider reports for this route alone (ADR 0403), a WhatsApp number's readings:
		// the messages a second it takes, which is the Integration's own limit under its
		// Connection's, and the recipients a day, of which the Connection keeps the lowest among its
		// Integrations. Nil where the Provider reports none. Nobody sets them by hand.
		field.Int("provider_max_per_second").
			Optional().
			Nillable(),
		field.Int("provider_max_per_day").
			Optional().
			Nillable(),
		// When a check or a send found the Provider refusing this route alone (a locked number, its
		// payment, a number not connected): the Integration is held (provider_refused) until it is
		// saved again, which clears it. Nil is not refused.
		field.Time("provider_refused_at").
			Annotations(Machine()).
			Optional().
			Nillable(),
	}
}

func (IntegrationProviderState) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("integration", Integration.Type).
			Ref("provider_state").
			Field("integration_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (IntegrationProviderState) Indexes() []ent.Index {
	return []ent.Index{
		// Serves both foreign keys: the Workspace's and the Integration's composite one.
		index.Fields("workspace_id", "integration_id"),
	}
}
