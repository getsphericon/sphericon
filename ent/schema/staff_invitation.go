package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffinvitationdelivery"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffpermission"
)

// StaffInvitation keeps the pending offer and its current activation attempt until
// cancellation or activation. The Instance audit log retains the history.
type StaffInvitation struct {
	ent.Schema
}

func (StaffInvitation) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "staff_invitations"}}
}

func (StaffInvitation) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (StaffInvitation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("inviter", StaffMember.Type).
			Ref("sent_invitations").
			Field("invited_by").
			Unique(),
	}
}

func (StaffInvitation) Indexes() []ent.Index {
	return []ent.Index{index.Fields("invited_by")}
}

func (StaffInvitation) Fields() []ent.Field {
	return []ent.Field{
		field.String("email").GoType(emailaddress.Address("")).NotEmpty().Unique().Immutable(),
		field.JSON("permissions", []staffpermission.Permission{}),
		// The Staff member who is shown the link: they issued the invitation, or reissued it last. It
		// ends when they can no longer issue it.
		field.Int64("invited_by").
			Optional().
			Nillable(),
		field.String("token_hash").NotEmpty().Sensitive().Unique(),
		field.String("activation_url_encrypted").Sensitive().Optional(),
		field.Enum("delivery_state").
			GoType(staffinvitationdelivery.State("")).
			Annotations(Machine()),
		field.Time("expires_at").Annotations(Attribute(reasonExpiry)),
		field.String("challenge_hash").Sensitive().Optional().Unique(),
		field.String("password_hash").Sensitive().Optional(),
		field.String("totp_secret_encrypted").Sensitive().Optional(),
		field.Time("challenge_expires_at").Annotations(Attribute(reasonExpiry)).Optional(),
	}
}
