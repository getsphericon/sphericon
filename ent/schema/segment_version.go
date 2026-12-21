package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/authorkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// SegmentVersion is one state of a Segment's Condition (ADR 0316, GLOSSARY: Segment version): the
// Segment's Condition as it was, numbered from 1 within the Segment, with when it was made and by
// whom. Every column is immutable: a version is never updated or deleted, and an archive of its
// Segment leaves it alone. A save that changes the Segment's Condition appends the next one.
type SegmentVersion struct {
	ent.Schema
}

func (SegmentVersion) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "segment_versions"}}
}

func (SegmentVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "segment_versions"}}
}

func (SegmentVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("segment_id").Immutable(),
		// The version's number within its Segment: 1, 2, 3.
		field.Int64("number").Positive().Immutable(),
		// The Condition of this state (conditiontree.Segment), jsonb (ADR 0169).
		field.JSON("condition", conditiontree.Segment{}).
			Immutable().
			Default(conditiontree.Segment{Group: conditiontree.Empty()}).
			Annotations(entsql.Default(emptyConditionSQL)),
		// Who made the version, as an author row keeps it (ADR 0132): the kind is absent for a write
		// that has no author (the migration's first version, a job). A User and a token are
		// referenced while they exist and set null when they go; their names are snapshots.
		field.Enum(AuthorKindColumn).GoType(authorkind.Kind("")).Immutable().Optional().Nillable(),
		field.Int64(AuthorUserColumn).Immutable().Optional().Nillable(),
		field.String(AuthorUserNameColumn).Immutable().Optional().Nillable(),
		field.Int64(AuthorTokenColumn).Immutable().Optional().Nillable(),
		field.String(AuthorTokenNameColumn).Immutable().Optional().Nillable(),
		field.String("client_name").Immutable().Optional().Nillable(),
		field.String("client_host").Immutable().Optional().Nillable(),
	}
}

func (SegmentVersion) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("segment", Segment.Type).
			Ref("versions").
			Field("segment_id").
			Unique().
			Required().
			Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("user", User.Type).
			Field(AuthorUserColumn).
			Unique().
			Immutable().
			Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.To("token", ApiToken.Type).
			Field(AuthorTokenColumn).
			Unique().
			Immutable().
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (SegmentVersion) Indexes() []ent.Index {
	return []ent.Index{
		// A number is the Segment's own: the save appends under the Workspace's lock. It leads with the
		// Workspace, so it also backs the key to the Segment.
		index.Fields(WorkspaceColumn, "segment_id", "number").Unique().StorageKey("segment_versions_by_workspace_number"),
		index.Fields(AuthorUserColumn),
		index.Fields(WorkspaceColumn, AuthorTokenColumn),
	}
}
