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

// OnsiteFormDailyFigures holds aggregate report counts for a published On-site form (ADR 0095).
type OnsiteFormDailyFigures struct{ ent.Schema }

func (OnsiteFormDailyFigures) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "onsite_form_daily_figures"}, entsql.WithUpsert(true)}
}

func (OnsiteFormDailyFigures) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "onsite_form_daily_figures"}}
}

func (OnsiteFormDailyFigures) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The version's On-site form, copied for the report across versions.
		field.Int64("onsite_form_id").Immutable(),
		field.Int64("version_id").Immutable(),
		// ISO date label in the Workspace's time zone when the interaction was accepted.
		field.String("day").NotEmpty().Immutable(),
		field.Enum("device").GoType(onsiteformdef.FigureDevice("")).Immutable(),
		field.Int64("views").NonNegative().Default(0),
		field.Int64("closes").NonNegative().Default(0),
		field.Int64("clicks").NonNegative().Default(0),
		field.Int64("submits").NonNegative(),
		field.Int64("new_contacts").NonNegative(),
		field.Int64("email_confirmations").NonNegative().Default(0),
		// Form submits a bot check caught (ADR 0315); they are no part of submits.
		field.Int64("spam").NonNegative().Default(0),
	}
}

func (OnsiteFormDailyFigures) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("onsite_form", OnsiteForm.Type).Field("onsite_form_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("version", OnsiteFormVersion.Type).Field("version_id").Unique().Required().Immutable().
			Annotations(OwnerKey{Field: "onsite_form_id"}, entsql.OnDelete(entsql.Cascade)),
	}
}

func (OnsiteFormDailyFigures) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "onsite_form_id", "day", "version_id", "device").
			Unique().StorageKey("onsite_form_daily_figures_bucket"),
		index.Fields("workspace_id", "version_id"),
		index.Fields("workspace_id", "onsite_form_id", "version_id"),
	}
}
