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

// AutomationFigureSkip is how many of the sends its AutomationFigure counts skipped were Skipped for
// one reason (ADR 0178): a row per reason that skipped any, so the rows add up to the figure's
// skipped and a reason none was skipped for has none. Each pruned batch adds to its count as it
// adds to the figure's (automationsunchecked.Module.AddPruned).
type AutomationFigureSkip struct {
	ent.Schema
}

func (AutomationFigureSkip) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "automation_figure_skips"}}
}

func (AutomationFigureSkip) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "automation_figure_skips"}}
}

func (AutomationFigureSkip) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("figure_id").
			Immutable(),
		field.Enum("reason").
			GoType(skipreason.Reason("")).
			Immutable(),
		field.Int("count").
			NonNegative(),
	}
}

func (AutomationFigureSkip) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("figure", AutomationFigure.Type).Ref("skips").Field("figure_id").Unique().Required().Immutable(),
	}
}

func (AutomationFigureSkip) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "figure_id", "reason").
			Unique().
			StorageKey("automation_figure_skips_workspace_figure_reason"),
	}
}
