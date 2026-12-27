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
// acceptance, an optional consent or a notice, set by a Staff member. What it says is its line, kept
// in its versions (ADR 0407); an item from before that has none, and is not asked until a Staff
// member writes one. It belongs to the Instance, not to a Workspace, so it has no scoped wrapper;
// only internal/signupitems reads and writes it. Delete discards an item (DiscardMixin, glossary
// Discard, ADR 0100): its versions keep the row, which leaves the sign-up form and the Staff list,
// is read-only and is never restored.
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
		// The item's name to a form's answers, the Staff console and the Instance audit log.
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
			Optional().
			SchemaType(varchar(200)).
			Deprecated("an item is its line (ADR 0407): the column is dropped by the next release (ADR 0368)"),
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
		// A version is never deleted, so an item that has one is never deleted either.
		edge.To("versions", SignupItemVersion.Type).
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
