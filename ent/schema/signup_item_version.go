package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/kernel/bounds/signupitemversionbounds"
)

// SignupItemVersion is one version of a Sign-up item's line (ADR 0407): its text, its number within
// the item and who saved it when (created_at). It is never updated or deleted: a changed line is a
// new version. The item's current version is the one with the highest number.
type SignupItemVersion struct {
	ent.Schema
}

func (SignupItemVersion) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "signup_item_versions"},
	}
}

func (SignupItemVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (SignupItemVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("item_id").
			Immutable(),
		// 1, 2, 3 within the item.
		field.Int("number").
			Immutable(),
		// Markdown, of text and https links only (signupline.Check).
		field.String("line").
			NotEmpty().
			// In characters, as the contract counts them: MaxLen counts bytes.
			MaxRuneLen(signupitemversionbounds.SignupItemLineMaxLength).
			SchemaType(varchar(signupitemversionbounds.SignupItemLineMaxLength)).
			Immutable(),
		field.Int64("created_by_id").
			Immutable(),
	}
}

func (SignupItemVersion) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("item", SignupItem.Type).
			Ref("versions").
			Field("item_id").
			Unique().
			Required().
			Immutable(),
		// A Staff member is never deleted (ADR 0026), so who saved the version always resolves.
		edge.To("created_by", StaffMember.Type).
			Field("created_by_id").
			Unique().
			Required().
			Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		// The decisions Users made on the version; a version that has one is never deleted.
		edge.To("consent_records", ConsentRecord.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (SignupItemVersion) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("item_id", "number").
			Unique(),
		index.Fields("created_by_id"),
	}
}
