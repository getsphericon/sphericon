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

// SegmentErasure holds the confirmation and running totals of a Segment Erasure (ADR 0283).
type SegmentErasure struct{ ent.Schema }

func (SegmentErasure) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "segment_erasures"}}
}

func (SegmentErasure) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "segment_erasures"}}
}

func (SegmentErasure) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("segment_id").Immutable().Annotations(NoKey{Reason: "The confirmed Segment id is provenance for the Audit log."}),
		field.Int64("member_id").Immutable().Annotations(NoKey{Reason: "The initiating Membership is a snapshot and can be removed."}),
		field.Int64("user_id").Immutable().Annotations(NoKey{Reason: "The initiating User is a snapshot and can be erased."}),
		field.String("actor_name").Optional().Immutable(),
		// The Segment version current when the erasure started (ADR 0316): the Condition every candidate is
		// re-checked against, so an edit of the Segment while the job runs cannot widen it.
		field.Int64("segment_version").Positive().Immutable().Annotations(NoKey{Reason: "Pairs with segment_id, which is provenance for the Audit log."}),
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
	}
}

func (SegmentErasure) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id").Unique().Annotations(entsql.IndexWhere("progress_state = 'running' OR progress_state = 'stopping'")),
		index.Fields("workspace_id", "segment_id", "id"),
	}
}
