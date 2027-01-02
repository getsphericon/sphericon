package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
)

// BroadcastSeriesCursor is how far the scheduler has decided the occurrences of a series, and what it
// last saw of the feed (ADR 0135). The scheduler writes it with no actor, so it is kept beside the
// series, as an Automation's cursor is (ADR 0126): not audited, and no revision of the series moves.
type BroadcastSeriesCursor struct{ ent.Schema }

func (BroadcastSeriesCursor) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "broadcast_series_cursors"},
		entsql.WithUpsert(true),
	}
}

func (BroadcastSeriesCursor) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "broadcast_series_cursors"}}
}

func (BroadcastSeriesCursor) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("broadcast_series_id").Immutable(),
		// The moment, on the Instance clock, up to which the occurrences are decided: the Publish that
		// made the series active, then each tick's now.
		field.Time("decided_through_at").Annotations(Machine()),
		// Since when the feed cannot be read; nil while it reads. Needs attention shows it.
		field.Time("feed_unreadable_since").
			Annotations(Attribute("an observation of the last read of the feed, written with its feed_read_at")).
			Optional().
			Nillable(),
		// When the feed was last read, whatever came of it.
		field.Time("feed_read_at").
			Annotations(Attribute("when the feed was last read")).
			Optional().
			Nillable(),
	}
}

func (BroadcastSeriesCursor) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From(broadcastSeriesEdge, BroadcastSeries.Type).
			Ref("cursor").
			Field("broadcast_series_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (BroadcastSeriesCursor) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "broadcast_series_id").
			Unique().
			StorageKey("broadcast_series_cursors_workspace_id_broadcast_series_id"),
	}
}

// BroadcastSeriesOccurrence is what one occurrence of a series came to: its issue, or why it was skipped
// (ADR 0135). Exactly one of the two is set; it is written once and kept as long as the series.
type BroadcastSeriesOccurrence struct{ ent.Schema }

func (BroadcastSeriesOccurrence) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "broadcast_series_occurrences"}}
}

func (BroadcastSeriesOccurrence) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "broadcast_series_occurrences"}}
}

func (BroadcastSeriesOccurrence) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("broadcast_series_id").Immutable(),
		field.Time("occurs_at").
			Annotations(Attribute(reasonHistory)).
			Immutable(),
		field.Int64("broadcast_id").
			Optional().
			Nillable().
			Immutable(),
		field.Enum("skip_reason").
			GoType(seriesdef.SkipReason("")).
			Optional().
			Nillable().
			Immutable(),
	}
}

func (BroadcastSeriesOccurrence) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From(broadcastSeriesEdge, BroadcastSeries.Type).
			Ref("occurrences").
			Field("broadcast_series_id").
			Unique().
			Required().
			Immutable(),
		// A Broadcast is never deleted but with its Workspace, after this row.
		edge.To("broadcast", Broadcast.Type).
			Field("broadcast_id").
			Unique().
			Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (BroadcastSeriesOccurrence) Indexes() []ent.Index {
	return []ent.Index{
		// One outcome per occurrence; the page reads a series' newest first on it.
		index.Fields("workspace_id", "broadcast_series_id", "occurs_at").
			Unique().
			StorageKey("broadcast_series_occurrences_occurs_at"),
		index.Fields("workspace_id", "broadcast_id").
			Unique().
			StorageKey("broadcast_series_occurrences_broadcast_id"),
	}
}

// BroadcastSeriesSeenItem is an item of a feed the series has seen, which no later issue carries (ADR
// 0135). It is kept as long as the series: a feed may show an old item again.
type BroadcastSeriesSeenItem struct{ ent.Schema }

func (BroadcastSeriesSeenItem) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "broadcast_series_seen_items"},
		entsql.WithUpsert(true),
	}
}

func (BroadcastSeriesSeenItem) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "broadcast_series_seen_items"}}
}

func (BroadcastSeriesSeenItem) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("broadcast_series_id").Immutable(),
		// The digest of the feed's address and the item's id (feeditem.Item.SeenKey).
		field.String("item_key").SchemaType(varchar(64)).MaxLen(64).Immutable(),
	}
}

func (BroadcastSeriesSeenItem) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From(broadcastSeriesEdge, BroadcastSeries.Type).
			Ref("seen_items").
			Field("broadcast_series_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (BroadcastSeriesSeenItem) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "broadcast_series_id", "item_key").
			Unique().
			StorageKey("broadcast_series_seen_items_item_key"),
	}
}
