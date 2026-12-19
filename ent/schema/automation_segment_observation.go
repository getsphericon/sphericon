package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/segmentverdict"
)

// AutomationSegmentObservation is the last verdict and the consumed evidence for one Contact
// in an active Segment Trigger's observation span (ADR 0303).
type AutomationSegmentObservation struct{ ent.Schema }

func (AutomationSegmentObservation) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "automation_segment_observations"}}
}

func (AutomationSegmentObservation) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("cursor_id").Immutable(),
		field.Int64("contact_id").Immutable(),
		field.Enum("verdict").GoType(segmentverdict.Verdict("")),
		field.Time("observed_at").Annotations(Attribute("the Instance time used to evaluate the verdict")),
		field.Int64("event_watermark").Comment("Latest evidence read under the Contact lock"),
	}
}

func (AutomationSegmentObservation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("cursor", AutomationOccurrenceCursor.Type).Field("cursor_id").Required().Unique().Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("contact", Contact.Type).Field("contact_id").Required().Unique().Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (AutomationSegmentObservation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "cursor_id", "contact_id").Unique().StorageKey("automation_segment_observations_cursor_contact"),
		index.Fields("workspace_id", "contact_id"),
	}
}
