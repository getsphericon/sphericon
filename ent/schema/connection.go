package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Connection is a named authorization for a Provider account. Sending is configured separately.
type Connection struct {
	ent.Schema
}

func (Connection) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "connections"},
		Audited{Action: "connection", NameField: NameColumn},
	}
}

func (Connection) Mixin() []ent.Mixin {
	// ColumnDefault: the last release creates a Connection without a revision (ADR 0368).
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "connections"}, DiscardMixin{}, RevisionMixin{ColumnDefault: true}}
}

func (Connection) Fields() []ent.Field {
	return []ent.Field{
		field.String(NameColumn).NotEmpty(),
		field.String("provider_id").GoType(providers.ID("")).NotEmpty().Immutable(),
		field.Int32("settings_version").Positive(),
		field.Bool("paused").Default(false).
			Annotations(Attribute("member-controlled availability independent of the enabled setting of each use")),
		field.Bool("managed").Immutable().
			Annotations(Attribute("whether the operator provisioned this Connection")),
		field.Bool("can_change_authorization").Immutable().
			Annotations(Attribute("operator grants credential rotation to Workspace managers")),
		field.Bool("can_set_pause").Immutable().
			Annotations(Attribute("operator grants pausing and resuming to Workspace managers")),
		field.Bool("can_delete").Immutable().
			Annotations(Attribute("operator grants removal to Workspace managers")),
		// Provider limit (ADR 0327): the most messages that may leave the account per second and per
		// rolling 24 hours, shared by every Sending integration through the Connection; the lower of
		// it and the quota the provider reports applies, this one on a tie. Nil means no limit of
		// that kind set.
		field.Int("max_per_second").
			Optional().
			Nillable().
			Positive(),
		field.Int("max_per_day").
			Optional().
			Nillable().
			Positive(),
		// From when a deal won at the CRM is an Order (ADR 0426): the moment a Member turned the setting on,
		// nil while it is off. A deal won before it makes none, whenever it is reported.
		field.Time("won_deals_counted_since").
			Optional().
			Nillable(),
		// Since when an Owner or Admin vouches for the subscribers of the account's service (ADR 0428): the
		// addresses it says are subscribed, of people whose consent is recorded, count as verified. Nil
		// while nobody does.
		field.Time("subscribers_vouched_since").
			Optional().
			Nillable(),
		field.String("external_account").Optional().Nillable().Immutable(),
		field.String("provider_account_id").Optional().Immutable().
			Annotations(Attribute("stable Provider identity verified for a credential-based Data source account")),
		// The key of the Connection's own address, /hooks/connections/{key}, which names the Connection
		// and so its Workspace. Set when the Connection is made, so its presence says nothing about the
		// setup (reception_verification_encrypted does); unset on a Connection of an earlier release
		// until its event reception is configured.
		field.String("reception_key").Optional().Unique().Sensitive().
			Annotations(UniqueOverAll{
				Reason: "a hook's address names one Connection for ever: a key a discarded Connection held is never served again",
			}),
		field.String("reception_verification_encrypted").Optional().Sensitive(),
		field.String("authorization_encrypted").Sensitive(),
	}
}

func (Connection) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("business_event_deliveries", BusinessEventDelivery.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("integrations", Integration.Type).Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("limiter", ConnectionLimiter.Type).Unique().Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("import_streams", ConnectionImportStream.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("sync_runs", ConnectionSyncRun.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("topic_subscriptions", ConnectionTopicSubscription.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		// They block the Connection's deletion (ADR 0402): only the platform's answer removes a list.
		edge.To("ad_audiences", AdAudience.Type).Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("warehouse_feed", WarehouseFeed.Type).Unique().Annotations(entsql.OnDelete(entsql.Cascade)),
		// What it read stays when it is deleted, which keeps its row (ADR 0427).
		edge.To("ad_spend", AdSpend.Type).Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("ad_spend_reading", AdSpendReading.Type).Unique().Annotations(entsql.OnDelete(entsql.Cascade)),
		// What the provider last said about the account (ADR 0327, ADR 0168) dies with it.
		edge.To("provider_state", ConnectionProviderState.Type).Unique().Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("system_state", ConnectionSystemState.Type).Unique().Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Connection) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", NameColumn, "id"),
		index.Fields("provider_id", "external_account").Unique().
			StorageKey("connections_active_external_account").
			Annotations(entsql.IndexWhere("discarded_at IS NULL AND external_account IS NOT NULL")),
	}
}
