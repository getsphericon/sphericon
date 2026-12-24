package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffpermission"
)

// StaffMember is a platform staff identity (ADR 0008, ADR 0026), separate from User: it
// has no Membership and no Workspace edge, so its store lives outside the scoped client.
type StaffMember struct {
	ent.Schema
}

func (StaffMember) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "staff_members"},
	}
}

func (StaffMember) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (StaffMember) Edges() []ent.Edge {
	return []ent.Edge{edge.To("sent_invitations", StaffInvitation.Type)}
}

func (StaffMember) Fields() []ent.Field {
	return []ent.Field{
		// Lower-cased, trimmed login address. A Staff member who is also a customer keeps
		// a User row under the same address: the two tables never meet.
		field.String("email").
			GoType(emailaddress.Address("")).
			NotEmpty().
			Unique(),
		field.JSON("permissions", []staffpermission.Permission{}).Optional(),
		field.Time("disabled_at").Annotations(Latch()).Optional().Nillable(),
		field.String("password_hash").
			Sensitive().
			NotEmpty(),
		// The TOTP secret sealed with the instance cipher. Set while enrolment is
		// pending (first login) and once it is confirmed; empty before the first login
		// and after a CLI reset.
		field.String("totp_secret_encrypted").
			Sensitive().
			Optional(),
		// When enrolment was confirmed with a valid code. Nil with a secret set is a
		// pending enrolment, which is not a second step yet.
		field.Time("totp_confirmed_at").
			Annotations(Machine()).
			Optional().
			Nillable(),
		// The last TOTP time step a code was accepted for: a code of that step or an
		// earlier one is refused, so each code works once.
		field.Int64("totp_last_step").
			Default(0),
		// The generation of the Staff member's sessions: a token carries the value current
		// at issuance and is refused once it differs.
		field.Int64("session_epoch").
			Default(0),
	}
}
