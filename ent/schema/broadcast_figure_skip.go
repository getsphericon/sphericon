package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
)

// BroadcastFigureSkip is how many of the messages its BroadcastFigure counts skipped were Skipped
// for one reason (ADR 0178): a row per reason that skipped any, so the rows add up to the figure's
// skipped and a reason none was skipped for has none. It is written with its figure, once, and
// never changed.
type BroadcastFigureSkip struct {
	ent.Schema
}

func (BroadcastFigureSkip) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "broadcast_figure_skips"}}
}

func (BroadcastFigureSkip) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "broadcast_figure_skips"}}
}

func (BroadcastFigureSkip) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("figure_id").
			Immutable(),
		field.Enum("reason").
			GoType(skipreason.Reason("")).
			Immutable(),
		field.Int("count").
			NonNegative().
			Immutable(),
	}
}

func (BroadcastFigureSkip) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("figure", BroadcastFigure.Type).Ref("skips").Field("figure_id").Unique().Required().Immutable(),
	}
}

func (BroadcastFigureSkip) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "figure_id", "reason").
			Unique().
			StorageKey("broadcast_figure_skips_workspace_figure_reason"),
	}
}
