package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// OrderReport is what the reports of a Connection have made known of one paid order (ADR 0386). A
// Provider's adapter keeps no state and reports the whole order each time, so this row is what the next
// report is compared with. It is written in the transaction that accepts the order's Events, under the
// Workspace's orders lock, and holds no personal data.
type OrderReport struct{ ent.Schema }

func (OrderReport) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "order_reports"}}
}

func (OrderReport) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "order_reports"}}
}

func (OrderReport) Fields() []ent.Field {
	return []ent.Field{
		// The scoped opaque key of the order, as its financial identity names it.
		field.String("order_key").NotEmpty().Immutable(),
		// The purchase known: its currency, its amount before refunds in canonical decimal text, and its
		// lines by the contract's line keys, each value as text.
		field.String("currency").NotEmpty().Immutable(),
		// Empty while no purchase is known: the first report disagreed with the accepted completion.
		field.String("total"),
		field.JSON("lines", []map[string]string{}),
		// The service's own `updated_at` of that purchase: an older report never replaces it.
		field.Time("purchase_updated_at").
			Annotations(Attribute("dates the purchase known; a report is ordered by it and no state follows from it")),
		// The time of the Event that last stated the purchase, so a later correction of the same second
		// is read after it.
		field.Time("purchase_stated_at").
			Annotations(Attribute("dates the last Event of the purchase; the next one is dated after it")),
		// The digests of the purchases reported with that `updated_at`, which has whole seconds: one
		// read again changes nothing, however many differ.
		field.JSON("reported_digests", []string{}),
	}
}

func (OrderReport) Indexes() []ent.Index {
	return []ent.Index{index.Fields("workspace_id", "order_key").Unique()}
}
