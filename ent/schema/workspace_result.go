package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// WorkspaceResult is one Result of the Workspace's Results list (ADR 0404): a name and the Event
// matcher of the Events it counts. A Result is removed outright, unless a Tag or a Custom field it
// names is being removed, which the Removal check refuses.
type WorkspaceResult struct {
	ent.Schema
}

func (WorkspaceResult) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "workspace_results"},
		Audited{Action: "workspace_result", NameField: NameColumn},
	}
}

func (WorkspaceResult) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "workspace_results"}, RevisionMixin{}}
}

func (WorkspaceResult) Fields() []ent.Field {
	return []ent.Field{
		field.String(NameColumn).
			NotEmpty(),
		field.JSON("matcher", eventmatcher.Matcher{}),
		// The Result's place in the list: lower comes first. Removing one leaves a gap.
		field.Int("position"),
	}
}

func (WorkspaceResult) Edges() []ent.Edge {
	return []ent.Edge{
		// The credits go with their Result, in the transaction that removes it.
		edge.To("credits", ResultCredit.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// The run that credits the past (at most one, ResultRecount's unique index).
		edge.To("recounts", ResultRecount.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (WorkspaceResult) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "name").
			Unique().
			StorageKey("workspace_results_workspace_id_name"),
	}
}
