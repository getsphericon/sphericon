package schema

import (
	"encoding/json"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// emptyConditionSQL is the empty Condition (conditiontree.Empty) as the default a column gives a
// row written without one: the group with no tests, which matches every Contact.
var emptyConditionSQL = string(lo.Must(json.Marshal(conditiontree.Empty())))

// Segment is a named Condition on Contacts (ADR 0016). Its name and Condition are Authored: who
// changes them is kept in SegmentAuthor, every author since it was made, since nothing approves a
// Segment (ADR 0132); its archive is not.
type Segment struct {
	ent.Schema
}

func (Segment) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "segments"},
		Audited{Action: "segment", NameField: NameColumn},
	}
}

func (Segment) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "segments"}, ArchiveMixin{}, RevisionMixin{}}
}

func (Segment) Edges() []ent.Edge {
	return []ent.Edge{
		// Its authors, which its reads list (ADR 0132).
		edge.From("authors", SegmentAuthor.Type).
			Ref("segment"),
		// Its versions (SegmentVersion), the Condition it has had.
		edge.To("versions", SegmentVersion.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Segment) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.String(NameColumn).
			Annotations(Authored{}).
			NotEmpty(),
		// The Segment's Condition (conditiontree.Segment), jsonb (ADR 0169); the empty group, with
		// no tests, matches every Contact.
		field.JSON("condition", conditiontree.Segment{}).
			Default(conditiontree.Segment{Group: conditiontree.Empty()}).
			Annotations(entsql.Default(emptyConditionSQL), Authored{}),
		// The number of the Segment's latest version (SegmentVersion, ADR 0316): 1 when it is made,
		// and the next one for each save that changes the Condition (set by the module's create, rule 8).
		// The Revision is the other counter, which every write moves.
		field.Int64("version").
			Annotations(Attribute("moved with the Condition: every save that changes it appends a version")).
			Positive(),
	}
}

func (Segment) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the external Segment list (ADR 0222): the keyset page newest first over
		// (created_at, id) inside one Workspace, which costs the same on every page.
		index.Fields("workspace_id", "created_at", "id"),
	}
}
