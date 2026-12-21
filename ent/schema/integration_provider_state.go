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
// time of its last Delivery notice, which is about the route. What the provider says about the
// account is its Connection's (ConnectionProviderState, ADR 0327). Callbacks write it, so it lives
// beside the Integration and moves no revision of it; one row per Integration, made with it.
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
		field.Int64("id").Immutable(),
		field.Int64("integration_id").
			Unique().
			Immutable(),
		// Receipt time of the most recent accepted Delivery notice for this Integration (ADR 0284).
		field.Time("last_delivery_notice_at").
			Annotations(Attribute(reasonLatest)).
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
