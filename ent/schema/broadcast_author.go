package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// BroadcastAuthor is an Author of a Broadcast (ADR 0132, GLOSSARY: Author): who wrote a change to
// its content since its last Schedule or Send, which stamp its unapproved rows approved. The scoped
// client writes it in the transaction of every write that changes an Authored field of the
// Broadcast; the review of the Broadcast reads its unapproved rows.
type BroadcastAuthor struct {
	ent.Schema
}

func (BroadcastAuthor) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "broadcast_authors"}}
}

func (BroadcastAuthor) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "broadcast_authors"}, AuthorMixin{Of: Broadcast.Type}}
}

func (BroadcastAuthor) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
	}
}
