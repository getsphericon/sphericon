package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
)

// OrderFact is one immutable financial input from the shop (ADR 0064). The scoped digest of the shop's
// order ID identifies the history even before its Order is projected or after its Contact is erased.
type OrderFact struct{ ent.Schema }

func (OrderFact) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "order_facts"}, entsql.WithUpsert(true)}
}

func (OrderFact) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "order_facts"}}
}

func (OrderFact) Fields() []ent.Field {
	return []ent.Field{
		field.Int("version").Default(1).Immutable(),
		field.String("order_key").NotEmpty().Immutable(),
		field.Enum("kind").GoType(orderfactkind.Kind("")).Immutable(),
		// The original purchase or refund in the main unit of the currency (ADR 0405), including an
		// oversized refund. Cancellation can omit its total.
		field.Other("total", decimal.Decimal{}).SchemaType(exactDecimal).Optional().Nillable().Immutable(),
		field.Int64("amount").Optional().Nillable().Immutable().
			Deprecated("the minor unit; total holds the main unit (ADR 0405)"),
		field.String("currency").NotEmpty().Immutable(),
		field.Time("occurred_at").Annotations(Attribute(reasonHistory)).Immutable(),
		orderSubmicroNanos(),
		field.String("event_key").NotEmpty().Immutable(),
		// The lines of the products a Completed or Updated sent (ADR 0162), null when it sent none:
		// the restatement in source order gives the Order those of the last fact that has them.
		field.JSON("lines", []map[string]any{}).Optional().Immutable(),
		field.String("refund_key").Optional().Nillable().NotEmpty().Immutable(),
	}
}

func (OrderFact) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "event_key").Unique(),
		index.Fields("workspace_id", "order_key", "refund_key").Unique().
			Annotations(entsql.IndexWhere("refund_key IS NOT NULL")),
		index.Fields("workspace_id", "order_key").Unique().
			Annotations(entsql.IndexWhere("kind = 'completed'")),
		index.Fields("workspace_id", "order_key", "occurred_at", "event_key"),
	}
}

// exactDecimal is the column of an amount of money in the main unit of the currency beside it: 12.5 is
// 12.50 USD. The number says it all, so no table of decimal places is needed to read a row (ADR 0405).
var exactDecimal = map[string]string{dialect.Postgres: "numeric"}

// The shop can send RFC 3339 nanoseconds. Both held adjustments and retained facts store the
// fraction below PostgreSQL's microsecond timestamp precision to preserve their source ordering.
func orderSubmicroNanos() ent.Field {
	return field.Int16("submicro_nanos").Default(0).Immutable()
}
