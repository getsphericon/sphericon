package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
)

// BroadcastSeriesAuthor is an Author of a Broadcast series (ADR 0132, GLOSSARY: Author): who wrote a
// change to its draft since its last Publish, which stamps its unapproved rows approved; a Revert
// deletes them.
type BroadcastSeriesAuthor struct {
	ent.Schema
}

func (BroadcastSeriesAuthor) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "broadcast_series_authors"}}
}

func (BroadcastSeriesAuthor) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "broadcast_series_authors"}, AuthorMixin{Of: BroadcastSeries.Type}}
}
