package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/erasureprogress"
)

// SegmentErasure holds the confirmation and running totals of an erasure of many Contacts (ADR 0283):
// a Segment's, or without a Segment the ones selected in the Contacts list.
type SegmentErasure struct{ ent.Schema }

func (SegmentErasure) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "segment_erasures"}}
}

func (SegmentErasure) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "segment_erasures"}}
}

func (SegmentErasure) Fields() []ent.Field {
	return []ent.Field{
		// The confirmed Segment, a key to it within the Workspace (ADR 0316): a Segment is archived, never deleted.
		// None for a selection.
		field.Int64("segment_id").Optional().Nillable().Immutable(),
		field.Int64("member_id").Immutable().Annotations(NoKey{Reason: "The initiating Membership is a snapshot and can be removed."}),
		field.Int64("user_id").Immutable().Annotations(NoKey{Reason: "The initiating User is a snapshot and can be erased."}),
		field.String("actor_name").Optional().Immutable(),
		// The Segment version current when the erasure started (ADR 0316): the Condition every candidate is
		// re-checked against, so an edit of the Segment while the job runs cannot widen it. Set with segment_id.
		field.Int64("segment_version").Positive().Optional().Nillable().Immutable().Annotations(NoKey{Reason: "The pin is read with segment_id as one pair; the version row is kept with its Segment."}),
		field.Enum("progress_state").GoType(erasureprogress.State("")).Annotations(Machine()),
		field.Int("batch").NonNegative(),
		field.Int("recoveries").NonNegative().Default(0),
		field.Int64("batch_upper_candidate_id").Optional().Nillable().Annotations(NoKey{Reason: "The admitted batch's upper bound must survive independent candidate Erasures."}),
		field.Int("total").Positive().Immutable(),
		field.Int("erased").NonNegative(),
		field.Int("kept").NonNegative(),
	}
}

func (SegmentErasure) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("candidates", SegmentErasureCandidate.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("segment", Segment.Type).
			Field("segment_id").
			Unique().
			Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (SegmentErasure) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id").Unique().Annotations(entsql.IndexWhere("progress_state = 'running' OR progress_state = 'stopping'")),
		index.Fields("workspace_id", "segment_id", "id"),
	}
}
