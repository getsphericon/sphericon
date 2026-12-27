package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ResultRecount is the run that credits a Workspace Result over the past (ADR 0404). Its row is
// there while the run is under way and is removed when it ends. The row is also the revision of the
// matcher the run credits: a changed matcher removes it and starts another, so a run whose row is
// gone stops.
type ResultRecount struct {
	ent.Schema
}

func (ResultRecount) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "result_recounts"}}
}

func (ResultRecount) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "result_recounts"}}
}

func (ResultRecount) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("result_id").
			Immutable(),
		// The Attribution window of the moment the run began, which it credits the past with.
		field.Int("window_days").
			Immutable(),
		// The checkpoint: the time and the id of the last Event the run walked (a click, or an Order
		// Completed for a Result that counts those). Null before the first batch.
		field.Time("checkpoint_at").
			Optional().
			Nillable().
			Annotations(Attribute("the run's place in its walk, read with checkpoint_event_id and never a state")),
		field.Int64("checkpoint_event_id").
			Optional().
			Nillable().
			Annotations(NoKey{Reason: "the run's place in its walk: the Event may be erased, and the walk goes on after it"}),
		// The progress: the Events the run walks, counted by its first batch, and those it has walked.
		field.Int("total").
			Optional().
			Nillable(),
		field.Int("processed").
			Default(0),
	}
}

func (ResultRecount) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("result", WorkspaceResult.Type).
			Ref("recounts").
			Field("result_id").
			Required().
			Immutable().
			Unique(),
	}
}

func (ResultRecount) Indexes() []ent.Index {
	return []ent.Index{
		// One run per Result, and the Result's foreign key.
		index.Fields("workspace_id", "result_id").
			Unique().
			StorageKey("result_recounts_workspace_id_result_id"),
	}
}
