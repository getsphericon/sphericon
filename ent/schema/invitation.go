package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/invitationsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// Invitation is a pending offer of Membership to an email address, made by an Organization into one
// or more of its Workspaces with a Role in each (InvitationWorkspace, ADR 0411); one made on a
// Workspace's team has one. It carries its own token + expiry (before any User exists), and becomes
// the Memberships on accept, which keeps the row as the latch and clears its address. It is not
// Workspace-owned. One to be a Billing member names that role of the Organization and no Workspace,
// and becomes the role on accept.
// owner is never invitable — only owner/admin manage members, and ownership is
// transferred, not invited.
type Invitation struct {
	ent.Schema
}

func (Invitation) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "invitations"}}
}

func (Invitation) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (Invitation) Fields() []ent.Field {
	return []ent.Field{
		// The Organization the Invitation is of. Null in a row the release before this one wrote
		// (ADR 0368), whose Organization is its Workspace's.
		field.Int64("organization_id").
			Optional().
			Nillable(),
		// What it was made from. The database's default is for the release before this one, which
		// invites from a Workspace's team alone.
		field.Enum("source").
			GoType(invitationsource.Source("")).
			Annotations(entsql.Default(string(invitationsource.Workspace))),
		// The role in the Organization the Invitation gives: a Billing member's, which comes with no
		// Workspace. Null for an Invitation to Workspaces.
		field.Enum("organization_role").
			GoType(organizationrole.Role("")).
			Optional().
			Nillable().
			Immutable(),
		// The one Workspace and Role of a row the release before this one wrote. A row with no
		// InvitationWorkspace reads them; this release writes InvitationWorkspace alone. They are
		// not marked Deprecated while they are read, which would leave them out of the query; the
		// release after drops them (ADR 0368).
		field.Int64(WorkspaceColumn).
			Optional().
			Nillable().
			Annotations(
				NotWorkspaceOwned{Reason: "an Invitation may admit to several Workspaces (ADR 0411)"},
				NoKey{Reason: "left for the previous release with no key of its own (ADR 0368)"},
			),
		field.Enum("role").
			GoType(memberrole.Invited("")).
			Optional().
			Nillable(),
		// The address the offer goes to, only while it is pending: acceptance clears it with the
		// latch, since the Membership and the Audit entry are what remain of the offer, and an
		// address kept there would outlive a User who deletes themself (ADR 0050).
		field.String("email").
			GoType(emailaddress.Address("")).
			NotEmpty().
			Optional().
			Nillable(),
		// SHA-256 of the raw invite token; the raw token is only ever in the link
		// (email + copy-link), never stored — mirrors api_token.secret_hash.
		field.String("token_hash").
			NotEmpty().
			Sensitive(),
		// The User who sent the invite or last resent it: it ends when they may no longer invite
		// (ADR 0354). Optional since an accepted one, only the latch, survives their deletion.
		field.Int64("invited_by").
			Optional().
			Nillable(),
		// The Organization token the Invitation was made with (ADR 0412), for one of source token:
		// it works while that token does.
		field.Int64("organization_token_id").
			Optional().
			Nillable(),
		field.Time("expires_at").
			Annotations(Attribute(reasonExpiry)),
		field.Time("accepted_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
	}
}

func (Invitation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("invitations").
			Field("organization_id").
			Unique(),
		edge.From("inviter", User.Type).
			Ref("sent_invitations").
			Field("invited_by").
			Unique(),
		edge.From("organization_token", OrganizationToken.Type).
			Ref("invitations").
			Field("organization_token_id").
			Unique(),
		// The release before this one deletes an Invitation by itself, so its rows go with it.
		edge.To("places", InvitationWorkspace.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// A Sign-in provider's sign-up held for the Sign-up items goes with its Invitation (ADR 0062).
		edge.To("pending_signups", PendingSignup.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Invitation) Indexes() []ent.Index {
	return []ent.Index{
		// The release before this one writes ON CONFLICT on it. One pending Invitation of an address
		// to a Workspace is held by the Workspace's lock (invitations.Module).
		index.Fields("workspace_id", "email").
			Unique().
			StorageKey("invitations_pending_workspace_email").
			Annotations(entsql.IndexWhere("accepted_at IS NULL")),
		index.Fields("workspace_id"),
		index.Fields("email"),
		index.Fields("organization_id"),
		index.Fields("invited_by"),
		index.Fields("organization_token_id"),
		// A link opens and is accepted by its token alone, so the lookup goes through this index
		// however many Invitations the Workspace has sent; the token is 32 random bytes, so it is
		// unique (declared as a fault by internal/domain/identity/invitations).
		index.Fields("token_hash").Unique(),
	}
}
