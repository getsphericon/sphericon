package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/kernel/bounds/signupitembounds"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupitemkind"
)

// SignupItem is one thing the Instance asks or tells a person at sign-up (ADR 0062): a required
// acceptance, an optional consent or a notice, set by a Staff member. It belongs to the Instance,
// not to a Workspace, so it has no scoped wrapper; only internal/signupitems reads and writes it.
// Delete discards an item (DiscardMixin, glossary Discard, ADR 0100): its published Legal document
// versions keep the row, which leaves the sign-up form, its public page and the Staff list, is
// read-only and is never restored.
type SignupItem struct {
	ent.Schema
}

func (SignupItem) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "signup_items"}}
}

func (SignupItem) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, DiscardMixin{}}
}

func (SignupItem) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The item's address: its public page is served at a fixed path of the key.
		field.String("key").
			NotEmpty().
			MaxLen(signupitembounds.KeyMaxLength).
			SchemaType(varchar(signupitembounds.KeyMaxLength)).
			Unique().
			Immutable().
			Annotations(UniqueOverAll{
				Reason: "a User's answers are matched to an item by its key, so a new item that took a deleted one's key would inherit its answers",
			}),
		field.String("title").
			NotEmpty().
			MaxLen(signupitembounds.TitleMaxLength).
			SchemaType(varchar(signupitembounds.TitleMaxLength)),
		field.Enum("kind").
			GoType(signupitemkind.Kind("")).
			Immutable(),
		// Where the item stands in the sign-up form, smallest first.
		field.Int("position"),
		// Whether the item stands for consent to the operator's mailings: a setting the Staff
		// member chooses, held by at most one item.
		field.Bool("mailings_consent").
			Annotations(Attribute(reasonSetting)).
			Default(false),
	}
}

func (SignupItem) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("draft", LegalDocumentDraft.Type).
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// A published version is never deleted, so an item that has one is never deleted either.
		edge.To("versions", LegalDocumentVersion.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (SignupItem) Indexes() []ent.Index {
	return []ent.Index{
		// At most one item is the mailings consent.
		index.Fields("mailings_consent").
			Unique().
			Annotations(entsql.IndexWhere("mailings_consent")),
	}
}
