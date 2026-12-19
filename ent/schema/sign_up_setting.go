package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"

	"github.com/getsphericon/sphericon/internal/vocabulary/signupchoice"
)

// SignUpSetting is the one row that holds the sign-up switch (ADR 0237): a Staff member's choice
// to open or close sign-up, a rule of who may become a User kept beside the Sign-up itself, in
// internal/domain/identity/signupswitch. It belongs to the Instance, not a Workspace (no
// Workspace edge, no scoped wrapper). Row id 1 is made by the first change of the switch; without
// it the switch follows the Mode.
type SignUpSetting struct {
	ent.Schema
}

func (SignUpSetting) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "sign_up_setting"},
		entsql.WithUpsert(true),
	}
}

func (SignUpSetting) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (SignUpSetting) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// Choice is a Staff member's choice to open or close sign-up; `mode_default` follows the
		// Mode (open in saas, closed in selfhosted).
		field.Enum("choice").
			GoType(signupchoice.Choice("")).
			Default("mode_default").
			Annotations(Attribute(reasonSetting)),
	}
}
