package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
)

// Membership is the join that grants a User access to a Workspace with a Role.
// Workspaces are reached through Memberships, not owned by a single User.
type Membership struct {
	ent.Schema
}

func (Membership) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "memberships"},
		entsql.WithUpsert(true),
	}
}

func (Membership) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "memberships"}}
}

func (Membership) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("user_id"),
		// The Member may dismiss the Setup checklist independently of the Workspace (ADR 0298).
		field.Time("setup_dismissed_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		// The User's permission level in this Workspace. owner + admin manage
		// members and invites; member cannot. Only owner may transfer ownership.
		field.Enum("role").GoType(memberrole.Role("")),
		// When the User was last reminded, a day before their grace under the
		// Workspace's Two-factor requirement ends, to set up a Second factor (ADR 0020).
		// A reminder counts for the grace it falls in, so a requirement switched off and
		// on again reminds anew.
		// How the person got in: the Workspace's creator, an accepted Invitation, or a
		// proven address on a Join domain.
		field.Enum("source").GoType(membershipsource.Source("")),
		// When an Owner or Admin deactivated the Membership, and the User who did (ADR 0318): a
		// Deactivated member has no access until a Reactivation clears both. The access machine
		// (memberships' accessTable) writes both in one compare-and-swap, after the Owner rules checked
		// under the lock of the Workspace's Owner rows.
		field.Time("deactivated_at").
			Annotations(Machine()).
			Optional().
			Nillable(),
		field.Int64("deactivated_by").
			Annotations(Attribute(reasonWithMachine)).
			Optional().
			Nillable(),
		field.Time("second_factor_reminded_at").
			Annotations(Attribute("when the last reminder went out; the reminder job claims a send by its value")).
			Optional().
			Nillable(),
	}
}

func (Membership) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("memberships").
			Field("user_id").
			Required().
			Unique(),
		// Who deactivated the Membership: the fact outlives that User's deletion.
		edge.To("deactivator", User.Type).
			Field("deactivated_by").
			Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
		// An Agent connection, a Personal token and the authorization code that mints an Agent connection end
		// with the Membership they belong to (ADR 0061).
		edge.To("agent_connections", APIToken.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("oauth_codes", OAuthCode.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// A CSV import outlives the Member who ran it, its Contacts and its report kept; its run
		// stops (ADR 0138).
		edge.To("contact_imports", ContactImport.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
		// An Image outlives the Member who uploaded it: it may be in mail already sent.
		edge.To("images", Image.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
		// A load of ad spend outlives the Member who loaded the file: its rows may still be undone.
		edge.To("ad_spend_loads", AdSpendLoad.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (Membership) Indexes() []ent.Index {
	return []ent.Index{
		// A User has at most one Membership per Workspace.
		index.Fields("user_id", "workspace_id").
			Unique(),
		// Backs the key to the User who deactivated the Membership.
		index.Fields("deactivated_by"),
	}
}
