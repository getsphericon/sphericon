package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// SegmentAuthor is an Author of a Segment (ADR 0132, GLOSSARY: Author): who wrote a change to its
// name or Condition. A Segment is never approved, so its rows keep every author since it was made;
// the scoped client writes them in the transaction of every such write, and the Segment's reads and
// the review of a Broadcast sent to it read them.
type SegmentAuthor struct {
	ent.Schema
}

func (SegmentAuthor) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "segment_authors"}}
}

func (SegmentAuthor) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "segment_authors"}, AuthorMixin{Of: Segment.Type}}
}

func (SegmentAuthor) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
	}
}
