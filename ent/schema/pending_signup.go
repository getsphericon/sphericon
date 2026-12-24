package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// PendingSignup is a Sign-in provider's sign-in held until the person follows the link mailed to
// the address (ADR 0048) or answers the Sign-up items (ADR 0062): what the provider said (the subject, a trusted email, a name) and the Invitation
// the flow began from, kept for a few minutes and no User yet. Submitting the answers creates
// the User, its Linked identity and first Workspace from it and deletes the row; following the
// mailed link deletes it too, and declining
// deletes it; a job prunes the expired ones. It belongs to no User and no Workspace; only
// internal/accounts reads and writes it. The subject is never logged.
type PendingSignup struct {
	ent.Schema
}

func (PendingSignup) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "pending_signups"},
		entsql.WithUpsert(true),
	}
}

func (PendingSignup) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (PendingSignup) Fields() []ent.Field {
	return []ent.Field{
		// The registry name of the Sign-in provider ("google").
		field.String("provider").
			NotEmpty().
			Immutable(),
		field.String("subject").
			Sensitive().
			NotEmpty().
			Immutable(),
		// The provider's trusted email, the address the sign-in is for.
		field.String("email").
			GoType(emailaddress.Address("")).
			NotEmpty().
			Immutable(),
		// The provider's name of the person, "" when it gave none.
		field.String("name").
			Default("").
			Immutable(),
		// The pending Invitation the sign-up accepts on submit, none for a plain sign-up.
		field.Int64("invitation_id").
			Optional().
			Nillable().
			Immutable(),
		// The Join link the sign-up joins the Workspace by on submit, none for another sign-up.
		field.Int64("join_link_id").
			Optional().
			Nillable().
			Immutable(),
		// Whether the person was shown to hold the address when the row was written: false while
		// the row waits for the mailed link, and for a provider that runs no mailbox.
		field.Bool("mailbox_proven").
			Default(false).
			Annotations(Attribute(reasonFact)).
			Immutable(),
		// When the link or the answers can no longer be submitted.
		field.Time("expires_at").
			Annotations(Attribute(reasonExpiry)).
			Immutable(),
	}
}

func (PendingSignup) Edges() []ent.Edge {
	return []ent.Edge{
		// A withdrawn Invitation takes the sign-up made for it along: it never becomes a plain one.
		edge.From("invitation", Invitation.Type).
			Ref("pending_signups").
			Field("invitation_id").
			Unique().
			Immutable(),
		edge.From("join_link", JoinLink.Type).
			Ref("pending_signups").
			Field("join_link_id").
			Unique().
			Immutable(),
	}
}

func (PendingSignup) Indexes() []ent.Index {
	return []ent.Index{
		// One pending sign-up per provider account: a new sign-in replaces it.
		index.Fields("provider", "subject").Unique(),
		index.Fields("invitation_id"),
		index.Fields("join_link_id"),
		index.Fields("expires_at"),
	}
}
