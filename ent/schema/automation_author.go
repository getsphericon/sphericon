package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// AutomationAuthor is an Author of a Automation (ADR 0132, GLOSSARY: Author): who wrote a change to its draft
// since its last Publish, which stamps its unapproved rows approved; a Revert deletes them. The
// scoped client writes it in the transaction of every write that changes an Authored field of the
// Automation's versions (schema.AuthoredThrough); the review of the Automation's draft reads its unapproved rows.
type AutomationAuthor struct {
	ent.Schema
}

func (AutomationAuthor) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "automation_authors"}}
}

func (AutomationAuthor) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "automation_authors"}, AuthorMixin{Of: Automation.Type}}
}

func (AutomationAuthor) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
	}
}
