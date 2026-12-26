package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

// OnsiteFormDailyStepFigures counts how often each Form step of a published On-site form was reached
// (ADR 0360).
type OnsiteFormDailyStepFigures struct{ ent.Schema }

func (OnsiteFormDailyStepFigures) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "onsite_form_daily_step_figures"}, entsql.WithUpsert(true)}
}

func (OnsiteFormDailyStepFigures) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "onsite_form_daily_step_figures"}}
}

func (OnsiteFormDailyStepFigures) Fields() []ent.Field {
	return []ent.Field{
		// The version's On-site form, copied for the report across versions.
		field.Int64("onsite_form_id").Immutable(),
		field.Int64("version_id").Immutable(),
		// ISO date label in the Workspace's time zone when the step was reached.
		field.String("day").NotEmpty().Immutable(),
		field.Enum("device").GoType(onsiteformdef.FigureDevice("")).Immutable(),
		// The id of the Form step in the version's content.
		field.String("step").NotEmpty().Immutable(),
		field.Int64("reached").NonNegative(),
	}
}

func (OnsiteFormDailyStepFigures) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("onsite_form", OnsiteForm.Type).Field("onsite_form_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("version", OnsiteFormVersion.Type).Field("version_id").Unique().Required().Immutable().
			Annotations(OwnerKey{Field: "onsite_form_id"}, entsql.OnDelete(entsql.Cascade)),
	}
}

func (OnsiteFormDailyStepFigures) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "onsite_form_id", "day", "version_id", "device", "step").
			Unique().StorageKey("onsite_form_daily_step_figures_bucket"),
		// The index of both of the version's keys: a version is of one On-site form.
		index.Fields("workspace_id", "version_id"),
	}
}
