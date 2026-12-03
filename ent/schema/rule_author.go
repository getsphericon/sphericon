package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// RuleAuthor is an Author of a Rule (ADR 0132, GLOSSARY: Author): who wrote a change to its draft
// since its last Publish, which stamps its unapproved rows approved; a Revert deletes them. The
// scoped client writes it in the transaction of every write that changes an Authored field of the
// Rule's versions (schema.AuthoredThrough); the review of the Rule's draft reads its unapproved rows.
type RuleAuthor struct {
	ent.Schema
}

func (RuleAuthor) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "rule_authors"}}
}

func (RuleAuthor) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "rule_authors"}, AuthorMixin{Of: Rule.Type}}
}

func (RuleAuthor) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
	}
}
