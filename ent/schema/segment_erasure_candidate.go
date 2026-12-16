package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// SegmentErasureCandidate is a pending Contact identity captured at confirmation. It has no
// Contact edge so an Erasure elsewhere leaves it pending to count as kept by this job.
type SegmentErasureCandidate struct{ ent.Schema }

func (SegmentErasureCandidate) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "segment_erasure_candidates"}}
}

func (SegmentErasureCandidate) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "segment_erasure_candidates"}}
}

func (SegmentErasureCandidate) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("segment_erasure_id").Immutable(),
		field.Int64("candidate_id").Immutable().Annotations(NoKey{Reason: "A Contact erased elsewhere still counts as a kept candidate."}),
	}
}

func (SegmentErasureCandidate) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("segment_erasure", SegmentErasure.Type).Ref("candidates").
			Field("segment_erasure_id").Required().Unique().Immutable(),
	}
}

func (SegmentErasureCandidate) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "segment_erasure_id", "candidate_id").Unique().StorageKey("segment_erasure_candidates_by_job"),
	}
}
