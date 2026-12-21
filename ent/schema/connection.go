package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/ordersubscription"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Connection is a named authorization for a Provider account. Sending is configured separately.
type Connection struct {
	ent.Schema
}

func (Connection) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "connections"}}
}

func (Connection) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "connections"}, DiscardMixin{}}
}

func (Connection) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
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
		field.String("external_account").Optional().Nillable().Immutable(),
		field.String("order_subscription_url").Optional().Nillable().Sensitive().Annotations(Sensitive{}),
		field.Enum("order_subscription_state").GoType(ordersubscription.State("")).Annotations(Machine()),
		field.Time("order_subscription_since").Optional().Nillable().
			Annotations(Attribute("start of the paid order subscription's current delivery window")),
		field.Time("last_store_sync_at").Optional().Nillable().
			Annotations(Attribute("most recent successful store synchronization for display")),
		field.String("authorization_encrypted").Sensitive().Annotations(Sensitive{}),
		field.Enum("customer_import_mode").GoType(customerimportmode.Mode("")),
		field.Strings("customer_import_fields").Optional(),
		field.Time("order_import_before").Optional().Nillable(),
		field.String("order_import_cursor").Optional().Sensitive().Annotations(Sensitive{}),
		field.Int64("order_import_processed").NonNegative().Default(0),
		field.Time("order_reconcile_from").Optional().Nillable().
			Annotations(Attribute("lower bound of the current reconciliation window")),
		field.Time("order_reconcile_until").Optional().Nillable().
			Annotations(Attribute("upper bound held fixed while a reconciliation window is paged")),
		field.String("order_reconcile_cursor").Optional().Sensitive().Annotations(Sensitive{}),
	}
}

func (Connection) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("store_order_events", StoreOrderEvent.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("integrations", Integration.Type).Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("limiter", ConnectionLimiter.Type).Unique().Annotations(entsql.OnDelete(entsql.Cascade)),
		// What the provider last said about the account (ADR 0327, ADR 0168) dies with it.
		edge.To("provider_state", ConnectionProviderState.Type).Unique().Annotations(entsql.OnDelete(entsql.Cascade)),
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
