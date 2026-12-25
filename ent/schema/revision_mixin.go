package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
)

// RevisionMixin gives a resource a person edits its revision (ADR 0119), starting at 1.
// internal/app/entclient's Revision hook adds one on every update of a type that has it that changes
// something, whoever writes; an edit names the revision it was made on, so a write over a change the
// editor has not seen is refused rather than lost. State a job writes lives in a table of its own
// beside the row (ADR 0168), so only a write of the row itself moves it.
type RevisionMixin struct {
	mixin.Schema

	// ColumnDefault gives the column the first revision in the database too, for a table the last
	// release already inserts into (ADR 0368).
	ColumnDefault bool
}

func (m RevisionMixin) Fields() []ent.Field {
	annotations := []schema.Annotation{Attribute("moved by every update of what an editor shows")}
	if m.ColumnDefault {
		annotations = append(annotations, entsql.Default("1"))
	}
	return []ent.Field{
		field.Int64(RevisionColumn).
			Annotations(annotations...).
			Positive().
			// The first revision is the application's rule, set by ent on every insert: a Go default,
			// which ent does not copy into the column, so a row written past ent, a fixture included, names
			// its own, whatever ColumnDefault gives a release that does not.
			DefaultFunc(firstRevision),
	}
}

// Annotations declare the kind the mixin gives: with a revision.
func (RevisionMixin) Annotations() []schema.Annotation {
	return []schema.Annotation{Revised{}}
}

// firstRevision is the revision a resource is created at (ADR 0119).
func firstRevision() int64 { return 1 }
