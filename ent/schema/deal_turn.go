package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/dealturnkind"
)

// DealTurn is one time a CRM's deal was won or left Won, of a Connection that counts won deals as Orders
// (ADR 0426). The reports of a deal come in any order and twice, so what each says is kept: a winning finds
// here that it has ended already, and a leaving the Orders it ends. It is written under the Workspace's
// orders lock and holds no personal data.
type DealTurn struct{ ent.Schema }

func (DealTurn) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "deal_turns"}}
}

func (DealTurn) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "deal_turns"}}
}

func (DealTurn) Fields() []ent.Field {
	return []ent.Field{
		// The digest of the CRM and its account, as an Order's.
		field.String("origin_key").NotEmpty().Immutable(),
		// The scoped opaque key of the deal.
		field.String("deal_key").NotEmpty().Immutable(),
		field.Enum("kind").GoType(dealturnkind.Kind("")).Immutable(),
		// The CRM's time of it, which with the deal names a winning.
		field.Time("turned_at").
			Annotations(Attribute(reasonHistory)).
			Immutable(),
		// Always false for a leaving. A winning without one is what the Connection counts.
		field.Bool("has_order").
			Annotations(Attribute("whether a report of the winning gave an amount and a currency an Order takes")),
	}
}

func (DealTurn) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "deal_key", "kind", "turned_at").Unique(),
		// The won deals of an account that made no Order, which its Connection shows.
		index.Fields("workspace_id", "origin_key", "turned_at").
			Annotations(entsql.IndexWhere("kind = 'won' AND NOT has_order")),
	}
}
